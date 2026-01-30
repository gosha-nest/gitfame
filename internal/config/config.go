package config

import (
	"github.com/spf13/pflag"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/filter"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/load"
)

type Config struct {
	Repository   string
	Revision     string
	OrderBy      string
	UseCommitter bool
	Format       string
	Extensions   []string
	Languages    []string
	Exclude      []string
	RestrictTo   []string
}

func NewConfig() *Config {
	return &Config{}
}

func (cfg *Config) Configure() error {
	pflag.StringVar(&cfg.Repository, "repository", ".", "path to repository")
	pflag.StringVar(&cfg.Revision, "revision", "HEAD", "which commit to use")
	pflag.StringVar(&cfg.OrderBy, "order-by", "lines", "sorting criteria")
	pflag.BoolVar(&cfg.UseCommitter, "use-committer", false, "use commiter instead of author")
	pflag.StringVar(&cfg.Format, "format", "tabular", "output format to use")
	pflag.StringSliceVar(&cfg.Extensions, "extensions", []string{}, "file extensions to use")
	pflag.StringSliceVar(&cfg.Languages, "languages", []string{}, "languages to use")
	pflag.StringSliceVar(&cfg.Exclude, "exclude", []string{}, "glob patterns to exclude")
	pflag.StringSliceVar(&cfg.RestrictTo, "restrict-to", []string{}, "glob patterns to use")

	pflag.Parse()

	err := cfg.Validate()

	return err
}

func (cfg *Config) ApplyFilters(files []string, langExt load.LangExt) []string {
	files = filter.Apply(files, cfg.RestrictTo, cfg.Exclude, cfg.Extensions, cfg.Languages, langExt)

	return files
}
