package server

import (
	"io/fs"
	"net/http"

	"gitlab-toolkit/internal/git"
	"gitlab-toolkit/internal/gitlab"
)

type Server struct {
	remote git.Remote
	gitlab gitlab.Client
	mux    *http.ServeMux
}

func New(remote git.Remote, token string, webContent fs.FS) Server {
	s := Server{
		remote: remote,
		gitlab: gitlab.NewClient(remote.Host, remote.Project, token),
		mux:    http.NewServeMux(),
	}

	s.mux.Handle("GET /", http.FileServer(http.FS(webContent)))
	s.mux.HandleFunc("GET /api/tags", s.handleListTags)
	s.mux.HandleFunc("DELETE /api/tags", s.handleDeleteTags)
	s.mux.HandleFunc("GET /api/artifacts", s.handleListArtifacts)
	s.mux.HandleFunc("DELETE /api/artifacts", s.handleDeleteArtifacts)

	return s
}

func (s Server) ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}
