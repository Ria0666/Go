package formatters

import (
	"encoding/csv"
	"fmt"
	"os"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

func GenerateCSVOutput(authorList []models.AuthorStats) error {
	csvWriter := csv.NewWriter(os.Stdout)
	defer csvWriter.Flush()

	headers := []string{"Name", "Lines", "Commits", "Files"}
	if err := csvWriter.Write(headers); err != nil {
		return fmt.Errorf("header write failure: %w", err)
	}

	for _, contributor := range authorList {
		record := []string{
			contributor.AuthorName,
			fmt.Sprintf("%d", contributor.CodeLines),
			fmt.Sprintf("%d", contributor.EditCount),
			fmt.Sprintf("%d", contributor.FileCount),
		}
		if err := csvWriter.Write(record); err != nil {
			return fmt.Errorf("record write failure for %s: %w", contributor.AuthorName, err)
		}
	}

	csvWriter.Flush()
	return nil
}
