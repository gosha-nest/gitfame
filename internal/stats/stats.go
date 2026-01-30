package stats

import (
	"fmt"
	"os"
	"sort"
	"sync"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/config"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/git"
)

type authorStats struct {
	lines   int
	commits map[string]bool
	files   map[string]bool
}

type FormattedAuthorStats struct {
	Author  string
	Lines   int
	Commits int
	Files   int
}

type blameRes struct {
	lines []git.BlameLine
	file  string
}

func calcSingle(
	cfg *config.Config,
	fileCh chan string,
	resCh chan blameRes,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	for file := range fileCh {
		blameOutput, err := git.Blame(cfg.Repository, cfg.Revision, file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			continue
		}

		lines := git.ParseBlameLines(blameOutput, cfg.UseCommitter)
		resCh <- blameRes{lines: lines, file: file}

		fmt.Fprintf(os.Stderr, "successful git blame for %s\n", file)
	}
}

func Calculate(cfg *config.Config, files []string) ([]FormattedAuthorStats, error) {
	numGoWorkers := min(8, len(files))
	fileCh := make(chan string, numGoWorkers)
	resCh := make(chan blameRes, numGoWorkers)

	var wg sync.WaitGroup

	for range numGoWorkers {
		wg.Add(1)

		go calcSingle(cfg, fileCh, resCh, &wg)
	}

	go func() {
		wg.Wait()
		close(resCh)
	}()

	go func() {
		for _, file := range files {
			fileCh <- file
		}

		close(fileCh)
	}()

	stats := make(map[string]*authorStats)

	for result := range resCh {
		for _, line := range result.lines {
			if stats[line.Author] == nil {
				stats[line.Author] = &authorStats{
					lines:   0,
					commits: make(map[string]bool),
					files:   make(map[string]bool),
				}
			}

			if line.ToBeCounted {
				stats[line.Author].lines++
			}

			stats[line.Author].commits[line.Commit] = true
			stats[line.Author].files[result.file] = true
		}
	}

	res := make([]FormattedAuthorStats, 0, len(stats))
	for author, dict := range stats {
		res = append(res, FormattedAuthorStats{
			Author:  author,
			Lines:   dict.lines,
			Commits: len(dict.commits),
			Files:   len(dict.files),
		})
	}

	sortOrderBy(res, &cfg.OrderBy)

	return res, nil
}

func sortOrderBy(stats []FormattedAuthorStats, orderBy *string) {
	sort.Slice(stats, func(i, j int) bool {
		a, b := stats[i], stats[j]

		switch *orderBy {
		case "lines":
			if a.Lines != b.Lines {
				return a.Lines > b.Lines
			}
		case "commits":
			if a.Commits != b.Commits {
				return a.Commits > b.Commits
			}
		case "files":
			if a.Files != b.Files {
				return a.Files > b.Files
			}
		}

		if a.Lines != b.Lines {
			return a.Lines > b.Lines
		}

		if a.Commits != b.Commits {
			return a.Commits > b.Commits
		}

		if a.Files != b.Files {
			return a.Files > b.Files
		}

		return a.Author < b.Author
	})
}
