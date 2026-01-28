package sorting

import (
	"sort"
	"strings"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type CommitSorter struct {
	entries []models.AuthorStats
}

func NewCommitSorter(data []models.AuthorStats) *CommitSorter {
	return &CommitSorter{entries: data}
}

func (cs *CommitSorter) compareElements(i, j int) bool {
	first := cs.entries[i]
	second := cs.entries[j]

	if first.EditCount != second.EditCount {
		return first.EditCount > second.EditCount
	}
	if first.CodeLines != second.CodeLines {
		return first.CodeLines > second.CodeLines
	}
	if first.FileCount != second.FileCount {
		return first.FileCount > second.FileCount
	}
	return strings.Compare(first.AuthorName, second.AuthorName) < 0
}

func (cs *CommitSorter) SortByCommits() []models.AuthorStats {
	sort.SliceStable(cs.entries, cs.compareElements)
	return cs.entries
}

func SortByCommitActivity(authors []models.AuthorStats) []models.AuthorStats {
	sorter := NewCommitSorter(authors)
	return sorter.SortByCommits()
}
