package sorting

import (
	"sort"
	"strings"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type FileSorter struct {
	entries []models.AuthorStats
}

func NewFileSorter(data []models.AuthorStats) *FileSorter {
	return &FileSorter{entries: data}
}

func (fs *FileSorter) compareElements(i, j int) bool {
	first := fs.entries[i]
	second := fs.entries[j]

	if first.FileCount != second.FileCount {
		return first.FileCount > second.FileCount
	}
	if first.CodeLines != second.CodeLines {
		return first.CodeLines > second.CodeLines
	}
	if first.EditCount != second.EditCount {
		return first.EditCount > second.EditCount
	}
	return strings.Compare(first.AuthorName, second.AuthorName) < 0
}

func (fs *FileSorter) SortByFiles() []models.AuthorStats {
	sort.SliceStable(fs.entries, fs.compareElements)
	return fs.entries
}

func SortByFileInvolvement(authors []models.AuthorStats) []models.AuthorStats {
	sorter := NewFileSorter(authors)
	return sorter.SortByFiles()
}
