package gitlab

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Client struct {
	Host    string
	Project string
	Token   string
	http    *http.Client
}

func NewClient(host, project, token string) Client {
	return Client{
		Host:    host,
		Project: project,
		Token:   token,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// --- Tags ---

type Tag struct {
	Name   string    `json:"name"`
	Commit TagCommit `json:"commit"`
}

type TagCommit struct {
	CreatedAt time.Time `json:"created_at"`
}

func (c Client) ListTags() ([]Tag, error) {
	var allTags []Tag
	page := 1

	for {
		endpoint := fmt.Sprintf("https://%s/api/v4/projects/%s/repository/tags?per_page=100&page=%d",
			c.Host, url.PathEscape(c.Project), page)

		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
		req.Header.Set("PRIVATE-TOKEN", c.Token)

		resp, err := c.doWithRetry(req)
		if err != nil {
			return nil, fmt.Errorf("failed to list remote tags: %w", err)
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("failed to read response: %w", err)
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("GitLab API error (HTTP %d): %s", resp.StatusCode, string(body))
		}

		var tags []Tag
		if err := json.Unmarshal(body, &tags); err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}

		if len(tags) == 0 {
			break
		}

		allTags = append(allTags, tags...)
		page++
	}

	return allTags, nil
}

func (c Client) DeleteTag(tagName string) error {
	endpoint := fmt.Sprintf("https://%s/api/v4/projects/%s/repository/tags/%s",
		c.Host, url.PathEscape(c.Project), url.PathEscape(tagName))

	req, err := http.NewRequest("DELETE", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("PRIVATE-TOKEN", c.Token)

	resp, err := c.doWithRetry(req)
	if err != nil {
		return fmt.Errorf("failed to delete remote tag %s: %w", tagName, err)
	}
	resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusOK {
		return nil
	}
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("tag not found on remote")
	}
	if resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("insufficient permissions - ensure your token has api or write_repository scope")
	}
	return fmt.Errorf("GitLab API error (HTTP %d)", resp.StatusCode)
}

// --- Artifacts ---

type Job struct {
	ID        int         `json:"id"`
	Name      string      `json:"name"`
	Ref       string      `json:"ref"`
	CreatedAt time.Time   `json:"created_at"`
	Pipeline  PipelineRef `json:"pipeline"`
	Artifacts []Artifact  `json:"artifacts"`
}

type PipelineRef struct {
	ID int `json:"id"`
}

type Artifact struct {
	FileType string `json:"file_type"`
	Size     int64  `json:"size"`
	Filename string `json:"filename"`
}

type JobInfo struct {
	ID         int       `json:"id"`
	Name       string    `json:"name"`
	Ref        string    `json:"ref"`
	PipelineID int       `json:"pipeline_id"`
	CreatedAt  time.Time `json:"created_at"`
	TotalSize  int64     `json:"total_size"`
}

type JobsPage struct {
	Jobs       []JobInfo
	Page       int
	PerPage    int
	TotalItems int
	TotalPages int
}

func (c Client) ListJobsWithArtifacts(page, perPage int) (JobsPage, error) {
	endpoint := fmt.Sprintf("https://%s/api/v4/projects/%s/jobs?per_page=%d&page=%d",
		c.Host, url.PathEscape(c.Project), perPage, page)

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return JobsPage{}, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("PRIVATE-TOKEN", c.Token)

	resp, err := c.doWithRetry(req)
	if err != nil {
		return JobsPage{}, fmt.Errorf("failed to list jobs: %w", err)
	}

	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return JobsPage{}, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return JobsPage{}, fmt.Errorf("GitLab API error (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var jobs []Job
	if err := json.Unmarshal(body, &jobs); err != nil {
		return JobsPage{}, fmt.Errorf("failed to parse response: %w", err)
	}

	var filtered []JobInfo
	for _, job := range jobs {
		var totalSize int64
		for _, a := range job.Artifacts {
			totalSize += a.Size
		}
		if totalSize > 0 {
			filtered = append(filtered, JobInfo{
				ID:         job.ID,
				Name:       job.Name,
				Ref:        job.Ref,
				PipelineID: job.Pipeline.ID,
				CreatedAt:  job.CreatedAt,
				TotalSize:  totalSize,
			})
		}
	}

	totalItems, _ := strconv.Atoi(resp.Header.Get("X-Total"))
	totalPages, _ := strconv.Atoi(resp.Header.Get("X-Total-Pages"))

	return JobsPage{
		Jobs:       filtered,
		Page:       page,
		PerPage:    perPage,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}, nil
}

type DeleteResult struct {
	Deleted    bool
	StatusCode int
	Message    string
}

func (c Client) DeleteJobArtifacts(jobID int) DeleteResult {
	// Use POST /jobs/:id/erase — reliably removes artifacts (+ job log)
	// The DELETE /jobs/:id/artifacts endpoint returns 204 but doesn't
	// actually remove artifacts on many GitLab versions
	return c.eraseJob(jobID)
}

func (c Client) deleteJobArtifactsAPI(jobID int) DeleteResult {
	endpoint := fmt.Sprintf("https://%s/api/v4/projects/%s/jobs/%d/artifacts",
		c.Host, url.PathEscape(c.Project), jobID)

	req, err := http.NewRequest("DELETE", endpoint, nil)
	if err != nil {
		return DeleteResult{Message: err.Error()}
	}
	req.Header.Set("PRIVATE-TOKEN", c.Token)

	resp, err := c.doWithRetry(req)
	if err != nil {
		return DeleteResult{Message: err.Error()}
	}

	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	fmt.Printf("DELETE job %d artifacts: HTTP %d %s\n", jobID, resp.StatusCode, string(body))

	if resp.StatusCode == http.StatusNoContent {
		return DeleteResult{Deleted: true, StatusCode: resp.StatusCode, Message: "deleted"}
	}
	return DeleteResult{
		StatusCode: resp.StatusCode,
		Message:    fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body)),
	}
}

func (c Client) eraseJob(jobID int) DeleteResult {
	endpoint := fmt.Sprintf("https://%s/api/v4/projects/%s/jobs/%d/erase",
		c.Host, url.PathEscape(c.Project), jobID)

	req, err := http.NewRequest("POST", endpoint, nil)
	if err != nil {
		return DeleteResult{Message: err.Error()}
	}
	req.Header.Set("PRIVATE-TOKEN", c.Token)

	resp, err := c.doWithRetry(req)
	if err != nil {
		return DeleteResult{Message: err.Error()}
	}

	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	fmt.Printf("ERASE job %d: HTTP %d %s\n", jobID, resp.StatusCode, string(body))

	if resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusOK {
		return DeleteResult{Deleted: true, StatusCode: resp.StatusCode, Message: "erased"}
	}
	if resp.StatusCode == http.StatusForbidden {
		return DeleteResult{
			StatusCode: resp.StatusCode,
			Message:    "insufficient permissions - ensure your token has api scope and you have Maintainer role",
		}
	}
	return DeleteResult{
		StatusCode: resp.StatusCode,
		Message:    fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(body)),
	}
}

// --- Shared ---

func (c Client) doWithRetry(req *http.Request) (*http.Response, error) {
	maxRetries := 3
	for i := range maxRetries {
		resp, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusTooManyRequests {
			return resp, nil
		}
		resp.Body.Close()
		if i < maxRetries-1 {
			time.Sleep(time.Duration(i+1) * time.Second)
		}
	}
	return nil, fmt.Errorf("rate limited after %d retries", maxRetries)
}
