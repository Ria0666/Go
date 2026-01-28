package sorting

import (
	"sort"
	"strings"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type LineSorter struct {
	entries []models.AuthorStats
}

func NewLineSorter(data []models.AuthorStats) *LineSorter {
	return &LineSorter{entries: data}
}

func (ls *LineSorter) compareElements(i, j int) bool {
	first := ls.entries[i]
	second := ls.entries[j]

	if first.CodeLines != second.CodeLines {
		return first.CodeLines > second.CodeLines
	}
	if first.EditCount != second.EditCount {
		return first.EditCount > second.EditCount
	}
	if first.FileCount != second.FileCount {
		return first.FileCount > second.FileCount
	}
	return strings.Compare(first.AuthorName, second.AuthorName) < 0
}

func (ls *LineSorter) SortByLines() []models.AuthorStats {
	sort.SliceStable(ls.entries, ls.compareElements)
	return ls.entries
}

func SortByCodeContribution(authors []models.AuthorStats) []models.AuthorStats {
	sorter := NewLineSorter(authors)
	return sorter.SortByLines()
}
