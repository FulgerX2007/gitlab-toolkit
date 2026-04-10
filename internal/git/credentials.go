package git

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

type Credentials struct {
	Username string
	Password string
}

func GetCredentials(host string) (Credentials, error) {
	cmd := exec.Command("git", "credential", "fill")
	cmd.Stdin = strings.NewReader(fmt.Sprintf("protocol=https\nhost=%s\n\n", host))

	out, err := cmd.Output()
	if err != nil {
		return Credentials{}, fmt.Errorf("no git credentials found for %s. Configure with: git config credential.helper store", host)
	}

	creds := Credentials{}
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := scanner.Text()
		if k, v, ok := strings.Cut(line, "="); ok {
			switch k {
			case "username":
				creds.Username = v
			case "password":
				creds.Password = v
			}
		}
	}

	if creds.Password == "" {
		return Credentials{}, fmt.Errorf("no password/token found in git credentials for %s", host)
	}

	return creds, nil
}
