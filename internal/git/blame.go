package git

import (
	"fmt"
	"os/exec"
	"strings"
)

func Blame(path, revision, file string) (string, error) {
	cmd := exec.Command("git", "blame", "--porcelain", revision, file)
	cmd.Dir = path

	res, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git blame for %s failed: %w", file, err)
	}

	if len(res) == 0 {
		cmdEmpty := exec.Command(
			"git",
			"log",
			"-1",
			"--format=%H%nauthor %an%ncommitter %cn",
			revision,
			"--",
			file,
		)
		cmdEmpty.Dir = path

		resEmpty, err := cmdEmpty.Output()
		if err != nil {
			return "", fmt.Errorf("git log for empy file %s failed: %w", file, err)
		}

		return string(resEmpty), nil
	}

	return string(res), nil
}

type BlameLine struct {
	Commit      string
	Author      string
	ToBeCounted bool
}

func ParseBlameLines(blameLines string, useCommitter bool) []BlameLine {
	var (
		parsedLines []BlameLine
		commit      string
		who         string
	)

	authorMap := make(map[string]string)
	committerMap := make(map[string]string)

	hasCode := false

	lines := strings.SplitSeq(blameLines, "\n")
	for line := range lines {
		if len(line) > 0 && !strings.HasPrefix(line, "\t") {
			fields := strings.Fields(line)
			if len(fields) > 0 && len(fields[0]) == 40 {
				commit = fields[0]
			}
		}

		if strings.HasPrefix(line, "author ") {
			authorMap[commit] = line[len("author")+1:]
		}

		if strings.HasPrefix(line, "committer ") {
			committerMap[commit] = line[len("committer")+1:]
		}

		if strings.HasPrefix(line, "\t") {
			hasCode = true

			if useCommitter {
				who = committerMap[commit]
			} else {
				who = authorMap[commit]
			}

			parsedLines = append(
				parsedLines,
				BlameLine{Commit: commit, Author: who, ToBeCounted: true},
			)
		}
	}

	if !hasCode && commit != "" {
		if useCommitter {
			who = committerMap[commit]
		} else {
			who = authorMap[commit]
		}

		if who != "" {
			parsedLines = append(
				parsedLines,
				BlameLine{Commit: commit, Author: who, ToBeCounted: false},
			)
		}
	}

	return parsedLines
}
