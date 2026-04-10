package git

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

type Remote struct {
	Host    string
	Project string
}

func DetectRemote() (Remote, error) {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	out, err := cmd.Output()
	if err != nil {
		return Remote{}, fmt.Errorf("not a git repository or no 'origin' remote configured")
	}

	url := strings.TrimSpace(string(out))
	return parseRemoteURL(url)
}

func parseRemoteURL(url string) (Remote, error) {
	sshRe := regexp.MustCompile(`^git@([^:]+):(.+?)(?:\.git)?$`)
	if m := sshRe.FindStringSubmatch(url); m != nil {
		return Remote{Host: m[1], Project: m[2]}, nil
	}

	httpsRe := regexp.MustCompile(`^https?://([^/]+)/(.+?)(?:\.git)?$`)
	if m := httpsRe.FindStringSubmatch(url); m != nil {
		return Remote{Host: m[1], Project: m[2]}, nil
	}

	return Remote{}, fmt.Errorf("unsupported remote URL format: %s", url)
}
