package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"gitlab-toolkit/internal/git"
)

type tagEntry struct {
	Name   string    `json:"name"`
	Date   time.Time `json:"date"`
	Local  bool      `json:"local"`
	Remote bool      `json:"remote"`
}

type tagsResponse struct {
	Project string     `json:"project"`
	Host    string     `json:"host"`
	Tags    []tagEntry `json:"tags"`
}

type tagsDeleteRequest struct {
	Tags  []string `json:"tags"`
	Scope string   `json:"scope"`
}

type tagDeleteResult struct {
	Name   string       `json:"name"`
	Local  deleteStatus `json:"local,omitempty"`
	Remote deleteStatus `json:"remote,omitempty"`
}

type deleteStatus struct {
	Deleted bool   `json:"deleted"`
	Error   string `json:"error,omitempty"`
}

func (s Server) handleListTags(w http.ResponseWriter, r *http.Request) {
	localTags, err := git.ListLocalTags()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	remoteTags, err := s.gitlab.ListTags()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	merged := make(map[string]tagEntry)

	for _, lt := range localTags {
		merged[lt.Name] = tagEntry{
			Name:  lt.Name,
			Date:  lt.Date,
			Local: true,
		}
	}

	for _, rt := range remoteTags {
		if existing, ok := merged[rt.Name]; ok {
			existing.Remote = true
			if existing.Date.IsZero() {
				existing.Date = rt.Commit.CreatedAt
			}
			merged[rt.Name] = existing
		} else {
			merged[rt.Name] = tagEntry{
				Name:   rt.Name,
				Date:   rt.Commit.CreatedAt,
				Remote: true,
			}
		}
	}

	tags := make([]tagEntry, 0, len(merged))
	for _, t := range merged {
		tags = append(tags, t)
	}

	for i := 0; i < len(tags); i++ {
		for j := i + 1; j < len(tags); j++ {
			if tags[j].Date.After(tags[i].Date) {
				tags[i], tags[j] = tags[j], tags[i]
			}
		}
	}

	resp := tagsResponse{
		Project: s.remote.Project,
		Host:    s.remote.Host,
		Tags:    tags,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (s Server) handleDeleteTags(w http.ResponseWriter, r *http.Request) {
	var req tagsDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Tags) == 0 {
		http.Error(w, "no tags specified", http.StatusBadRequest)
		return
	}

	if req.Scope == "" {
		req.Scope = "both"
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	for i, tagName := range req.Tags {
		result := tagDeleteResult{Name: tagName}

		if req.Scope == "local" || req.Scope == "both" {
			errs := git.DeleteLocalTags([]string{tagName})
			if errs[tagName] != nil {
				result.Local = deleteStatus{Deleted: false, Error: errs[tagName].Error()}
			} else {
				result.Local = deleteStatus{Deleted: true}
			}
		}

		if req.Scope == "remote" || req.Scope == "both" {
			if err := s.gitlab.DeleteTag(tagName); err != nil {
				result.Remote = deleteStatus{Deleted: false, Error: err.Error()}
			} else {
				result.Remote = deleteStatus{Deleted: true}
			}
		}

		data, _ := json.Marshal(map[string]any{
			"result": result,
			"index":  i + 1,
			"total":  len(req.Tags),
		})
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}

	fmt.Fprintf(w, "data: {\"done\":true}\n\n")
	flusher.Flush()
}
