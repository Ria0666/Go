package formatters

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

func FormatAsTable(authors []models.AuthorStats) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 1, 1, ' ', tabwriter.TabIndent)

	if _, err := fmt.Fprintln(w, "Name\tLines\tCommits\tFiles"); err != nil {
		return err
	}

	for _, author := range authors {
		name := strings.ReplaceAll(author.AuthorName, "\t", " ")
		if _, err := fmt.Fprintf(w, "%s\t%d\t%d\t%d\n", name, author.CodeLines, author.EditCount, author.FileCount); err != nil {
			return err
		}
	}

	if err := w.Flush(); err != nil {
		return err
	}

	return nil
}
