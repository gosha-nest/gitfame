package config

import (
	"fmt"
	"os"
	"os/exec"
)

func (cfg *Config) checkRepository() error {
	if _, err := os.Stat(cfg.Repository); err != nil {
		return fmt.Errorf("invalid repository: %s: %w", cfg.Repository, err)
	}

	return nil
}

func (cfg *Config) checkRevision() error {
	cmd := exec.Command("git", "rev-parse", "--verify", cfg.Revision)
	cmd.Dir = cfg.Repository

	_, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("invalid revision: %s: %w", cfg.Revision, err)
	}

	return nil
}

func (cfg *Config) checkOrderBy() error {
	switch cfg.OrderBy {
	case "lines", "commits", "files":
		return nil
	default:
		return fmt.Errorf("invalid order-by: %s", cfg.OrderBy)
	}
}

func (cfg *Config) checkFormat() error {
	switch cfg.Format {
	case "tabular", "csv", "json", "json-lines":
		return nil
	default:
		return fmt.Errorf("invalid format: %s", cfg.Format)
	}
}

func (cfg *Config) Validate() error {
	if err := cfg.checkRepository(); err != nil {
		return err
	}

	if err := cfg.checkRevision(); err != nil {
		return err
	}

	if err := cfg.checkOrderBy(); err != nil {
		return err
	}

	if err := cfg.checkFormat(); err != nil {
		return err
	}

	return nil
}
