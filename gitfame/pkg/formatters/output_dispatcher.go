package formatters

import (
	"fmt"
	"os"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type OutputDispatcher struct {
	formatType string
}

func NewOutputDispatcher(format string) *OutputDispatcher {
	return &OutputDispatcher{formatType: format}
}

func (od *OutputDispatcher) ValidateFormat() bool {
	supportedFormats := map[string]bool{
		"tabular":    true,
		"csv":        true,
		"json":       true,
		"json-lines": true,
		"table":      true,
		"jsonl":      true,
	}
	return supportedFormats[od.formatType]
}

func (od *OutputDispatcher) normalizeFormat() string {
	switch od.formatType {
	case "tabular":
		return "table"
	case "json-lines":
		return "jsonl"
	default:
		return od.formatType
	}
}

func (od *OutputDispatcher) DispatchOutput(authors []models.AuthorStats) error {
	normalizedFormat := od.normalizeFormat()

	switch normalizedFormat {
	case "table":
		return FormatAsTable(authors)
	case "csv":
		return GenerateCSVOutput(authors)
	case "json":
		return GenerateJSONOutput(authors)
	case "jsonl":
		return GenerateJSONLOutput(authors)
	default:
		return fmt.Errorf("unknown output format: %s", od.formatType)
	}
}

func ProduceOutput(authors []models.AuthorStats, format string) error {
	dispatcher := NewOutputDispatcher(format)

	if !dispatcher.ValidateFormat() {
		fmt.Fprintln(os.Stderr, "Invalid format specified:", format)
		os.Exit(1)
	}

	return dispatcher.DispatchOutput(authors)
}
