package cli

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"gitlab.com/slon/shad-go/gitfame/pkg/analysis"
	"gitlab.com/slon/shad-go/gitfame/pkg/formatters"
	"gitlab.com/slon/shad-go/gitfame/pkg/models"
	"gitlab.com/slon/shad-go/gitfame/pkg/sorting"
)

type CLIApp struct {
	settings *models.ScanSettings
}

func NewCLIApp() *CLIApp {
	return &CLIApp{}
}

func (app *CLIApp) Setup() error {
	app.settings = app.readOptions()
	return nil
}

func (app *CLIApp) Run() int {
	results, err := analysis.ScanCodebase(app.settings)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Scan failed:", err)
		return 1
	}

	sorting.OrganizeResults(results, app.settings.ArrangeBy)

	if err := formatters.ProduceOutput(results, app.settings.OutputStyle); err != nil {
		fmt.Fprintln(os.Stderr, "Output error:", err)
		return 1
	}

	return 0
}

func (app *CLIApp) readOptions() *models.ScanSettings {
	cfg := &models.ScanSettings{}

	// Оригинальные флаги
	flag.StringVar(&cfg.CodebasePath, "repository", ".", "path to git repository")
	flag.StringVar(&cfg.VersionRef, "revision", "HEAD", "commit reference")
	flag.StringVar(&cfg.ArrangeBy, "order-by", "lines", "key for sorting results")
	flag.BoolVar(&cfg.TrackCommitters, "use-committer", false, "use committer instead of author")
	flag.StringVar(&cfg.OutputStyle, "format", "tabular", "output format")

	// Для совместимости с тестами
	var extensions, languages, excludePatterns, restrictToPatterns string
	flag.StringVar(&extensions, "extensions", "", "file extensions filter (comma-separated)")
	flag.StringVar(&languages, "languages", "", "programming languages filter (comma-separated)")
	flag.StringVar(&excludePatterns, "exclude", "", "exclude file patterns (comma-separated)")
	flag.StringVar(&restrictToPatterns, "restrict-to", "", "include only file patterns (comma-separated)")

	flag.Parse()

	if cfg.ArrangeBy != "lines" && cfg.ArrangeBy != "commits" && cfg.ArrangeBy != "files" {
		fmt.Fprintln(os.Stderr, "Invalid order-by value:", cfg.ArrangeBy)
		os.Exit(1)
	}

	cfg.AllowExtensions = splitCSV(extensions)
	cfg.AllowLanguages = splitCSV(languages)
	cfg.SkipPatterns = splitCSV(excludePatterns)
	cfg.KeepPatterns = splitCSV(restrictToPatterns)

	return cfg
}

func splitCSV(input string) []string {
	if input == "" {
		return []string{}
	}
	return strings.Split(input, ",")
}

func Launch() {
	app := NewCLIApp()
	if err := app.Setup(); err != nil {
		fmt.Fprintln(os.Stderr, "Setup failed:", err)
		os.Exit(1)
	}

	exitCode := app.Run()
	os.Exit(exitCode)
}
