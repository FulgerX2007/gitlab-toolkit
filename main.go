package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os/exec"
	"runtime"

	"gitlab-toolkit/internal/git"
	"gitlab-toolkit/internal/server"
)

//go:embed web/*
var webFS embed.FS

func main() {
	port := flag.Int("port", 8080, "HTTP server port")
	flag.Parse()

	remote, err := git.DetectRemote()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	fmt.Printf("Detected GitLab: %s / %s\n", remote.Host, remote.Project)

	creds, err := git.GetCredentials(remote.Host)
	if err != nil {
		log.Fatalf("Error getting credentials: %v", err)
	}
	fmt.Println("Credentials loaded successfully")

	webContent, _ := fs.Sub(webFS, "web")

	addr := fmt.Sprintf(":%d", *port)
	url := fmt.Sprintf("http://localhost:%d", *port)
	fmt.Printf("Starting server at %s\n", url)

	go openBrowser(url)

	srv := server.New(remote, creds.Password, webContent)
	if err := srv.ListenAndServe(addr); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}
	_ = cmd.Start()
}
