package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type artifactEntry struct {
	JobID      int    `json:"job_id"`
	JobName    string `json:"job_name"`
	Ref        string `json:"ref"`
	PipelineID int    `json:"pipeline_id"`
	CreatedAt  string `json:"created_at"`
	Size       int64  `json:"size"`
}

type artifactsResponse struct {
	Project    string          `json:"project"`
	Host       string          `json:"host"`
	Artifacts  []artifactEntry `json:"artifacts"`
	TotalSize  int64           `json:"total_size"`
	Page       int             `json:"page"`
	PerPage    int             `json:"per_page"`
	TotalItems int             `json:"total_items"`
	TotalPages int             `json:"total_pages"`
}

type artifactsDeleteRequest struct {
	JobIDs []int `json:"job_ids"`
}

type artifactDeleteResult struct {
	JobID   int    `json:"job_id"`
	Deleted bool   `json:"deleted"`
	Status  string `json:"status,omitempty"`
	Error   string `json:"error,omitempty"`
}

func (s Server) handleListArtifacts(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if perPage < 1 || perPage > 200 {
		perPage = 50
	}

	result, err := s.gitlab.ListJobsWithArtifacts(page, perPage)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var totalSize int64
	entries := make([]artifactEntry, 0, len(result.Jobs))
	for _, j := range result.Jobs {
		totalSize += j.TotalSize
		entries = append(entries, artifactEntry{
			JobID:      j.ID,
			JobName:    j.Name,
			Ref:        j.Ref,
			PipelineID: j.PipelineID,
			CreatedAt:  j.CreatedAt.Format("2006-01-02T15:04:05Z"),
			Size:       j.TotalSize,
		})
	}

	resp := artifactsResponse{
		Project:    s.remote.Project,
		Host:       s.remote.Host,
		Artifacts:  entries,
		TotalSize:  totalSize,
		Page:       result.Page,
		PerPage:    result.PerPage,
		TotalItems: result.TotalItems,
		TotalPages: result.TotalPages,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s Server) handleDeleteArtifacts(w http.ResponseWriter, r *http.Request) {
	var req artifactsDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.JobIDs) == 0 {
		http.Error(w, "no job IDs specified", http.StatusBadRequest)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	for i, jobID := range req.JobIDs {
		dr := s.gitlab.DeleteJobArtifacts(jobID)
		result := artifactDeleteResult{
			JobID:   jobID,
			Deleted: dr.Deleted,
			Status:  dr.Message,
		}
		if !dr.Deleted {
			result.Error = dr.Message
		}

		data, _ := json.Marshal(map[string]any{
			"result": result,
			"index":  i + 1,
			"total":  len(req.JobIDs),
		})
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}

	fmt.Fprintf(w, "data: {\"done\":true}\n\n")
	flusher.Flush()
}
