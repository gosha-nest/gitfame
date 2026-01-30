package git

import (
	"fmt"
	"os/exec"
	"strings"
)

func ListFiles(path, revision *string) ([]string, error) {
	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", *revision)
	cmd.Dir = *path

	res, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to find repo files in %s: %w", *path, err)
	}

	files := strings.Split(string(res), "\n")

	return files[:len(files)-1], nil
}
