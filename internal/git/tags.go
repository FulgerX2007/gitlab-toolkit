package git

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type LocalTag struct {
	Name string
	Date time.Time
}

func ListLocalTags() ([]LocalTag, error) {
	cmd := exec.Command("git", "tag", "-l", "--sort=-creatordate",
		"--format=%(refname:short)\t%(creatordate:iso8601)")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list local tags: %w", err)
	}

	var tags []LocalTag
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		name := parts[0]
		var date time.Time
		if len(parts) > 1 && parts[1] != "" {
			date, _ = time.Parse("2006-01-02 15:04:05 -0700", parts[1])
		}
		tags = append(tags, LocalTag{Name: name, Date: date})
	}
	return tags, nil
}

func DeleteLocalTags(tags []string) map[string]error {
	results := make(map[string]error, len(tags))
	for _, tag := range tags {
		cmd := exec.Command("git", "tag", "-d", tag)
		if err := cmd.Run(); err != nil {
			results[tag] = fmt.Errorf("failed to delete: %w", err)
		} else {
			results[tag] = nil
		}
	}
	return results
}
