package format

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

type jsonStat struct {
	Author  string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`
}

func writeCSV(stats []stats.FormattedAuthorStats) error {
	writer := csv.NewWriter(os.Stdout)

	if err := writer.Write([]string{"Name", "Lines", "Commits", "Files"}); err != nil {
		return fmt.Errorf("failed to write csv: %w", err)
	}

	for _, stat := range stats {
		data := []string{
			stat.Author,
			strconv.Itoa(stat.Lines),
			strconv.Itoa(stat.Commits),
			strconv.Itoa(stat.Files),
		}
		if err := writer.Write(data); err != nil {
			return fmt.Errorf("failed to write csv: %w", err)
		}
	}

	writer.Flush()

	return nil
}

func writeJSON(stats []stats.FormattedAuthorStats) error {
	jsonStats := make([]jsonStat, len(stats))
	for i, stat := range stats {
		jsonStats[i] = jsonStat{
			Author:  stat.Author,
			Lines:   stat.Lines,
			Commits: stat.Commits,
			Files:   stat.Files,
		}
	}

	data, err := json.Marshal(jsonStats)
	if err != nil {
		return fmt.Errorf("failed to write json: %w", err)
	}

	fmt.Println(string(data))

	return nil
}

func writeJSONLines(stats []stats.FormattedAuthorStats) error {
	for _, stat := range stats {
		jsonData := jsonStat{
			Author:  stat.Author,
			Lines:   stat.Lines,
			Commits: stat.Commits,
			Files:   stat.Files,
		}

		data, err := json.Marshal(jsonData)
		if err != nil {
			return fmt.Errorf("failed to write json-lines: %w", err)
		}

		fmt.Println(string(data))
	}

	return nil
}

func writeTabular(stats []stats.FormattedAuthorStats) error {
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 1, ' ', 0)
	fmt.Fprintln(writer, "Name\tLines\tCommits\tFiles")

	for _, stat := range stats {
		fmt.Fprintf(writer, "%s\t%d\t%d\t%d\n", stat.Author, stat.Lines, stat.Commits, stat.Files)
	}

	err := writer.Flush()
	if err != nil {
		return fmt.Errorf("failed to write tabular: %w", err)
	}

	return nil
}

func ApplyFormatOutput(stats []stats.FormattedAuthorStats, format *string) error {
	switch *format {
	case "csv":
		return writeCSV(stats)
	case "json":
		return writeJSON(stats)
	case "json-lines":
		return writeJSONLines(stats)
	default:
		return writeTabular(stats)
	}
}
