package filter

import (
	"path/filepath"
	"strings"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/load"
)

func checkPatterns(file *string, patterns []string) bool {
	for _, pattern := range patterns {
		matched, _ := filepath.Match(pattern, *file)
		if matched {
			return true
		}
	}

	return false
}

func availableExts(extensions, languages []string, langExt load.LangExt) map[string]bool {
	extMap := make(map[string]bool)

	if len(extensions) > 0 || len(languages) > 0 {
		for _, ext := range extensions {
			extMap[ext] = true
		}

		for _, lang := range languages {
			if exts, ok := langExt[strings.ToLower(lang)]; ok {
				for _, ext := range exts {
					extMap[ext] = true
				}
			}
		}
	}

	return extMap
}

func Apply(
	files, restrictTo, exclude, extensions, languages []string,
	langExt load.LangExt,
) []string {
	extMap := availableExts(extensions, languages, langExt)
	i := 0

	for _, file := range files {
		if (len(restrictTo) > 0 && !checkPatterns(&file, restrictTo)) ||
			(len(exclude) > 0 && checkPatterns(&file, exclude)) {
			continue
		}

		if len(extensions) > 0 || len(languages) > 0 {
			ext := filepath.Ext(file)
			if _, ok := extMap[ext]; !ok {
				continue
			}
		}

		files[i] = file
		i++
	}

	return files[:i]
}
