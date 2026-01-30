package load

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed language_extensions.json
var file []byte

type LangExt map[string][]string

type langItem struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	Extensions []string `json:"extensions"`
}

func ReadLangs() (LangExt, error) {
	var items []langItem
	if err := json.Unmarshal(file, &items); err != nil {
		return nil, fmt.Errorf("failed to read from json: %w", err)
	}

	d := make(LangExt, 0)
	for _, item := range items {
		d[strings.ToLower(item.Name)] = item.Extensions
	}

	return d, nil
}
