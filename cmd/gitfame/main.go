//go:build !solution

package main

import (
	"fmt"
	"os"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/config"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/format"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/git"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/load"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

func printProgress(msg string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "%s\n", msg)
}

func main() {
	cfg := config.NewConfig()
	err := cfg.Configure()
	printProgress("\tsuccessfully parsed input", err)

	files, err := git.ListFiles(&cfg.Repository, &cfg.Revision)
	printProgress("\tsuccessfully loaded repo files", err)

	langMap, err := load.ReadLangs()
	printProgress("\tsuccessfully loaded languages", err)

	filteredFiles := cfg.ApplyFilters(files, langMap)

	res, err := stats.Calculate(cfg, filteredFiles)
	printProgress("\tsuccessfully calculated stats", err)

	err = format.ApplyFormatOutput(res, &cfg.Format)
	printProgress("\tgitfame finished with 0 errors", err)
}
