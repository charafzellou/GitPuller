package main

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strconv"
)

// gitCommand builds a git command that authenticates with the token when it
// talks to the host of repoURL. The header is passed through the environment so
// it never appears in the process arguments or in the clone's config.
func gitCommand(dir string, repoURL string, token string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")

	u, err := url.Parse(repoURL)
	if token == "" || err != nil || u.Host == "" {
		return cmd
	}
	n, _ := strconv.Atoi(os.Getenv("GIT_CONFIG_COUNT"))
	credentials := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + token))
	cmd.Env = append(cmd.Env,
		fmt.Sprintf("GIT_CONFIG_KEY_%d=http.%s://%s/.extraHeader", n, u.Scheme, u.Host),
		fmt.Sprintf("GIT_CONFIG_VALUE_%d=Authorization: Basic %s", n, credentials),
		fmt.Sprintf("GIT_CONFIG_COUNT=%d", n+1),
	)
	return cmd
}
