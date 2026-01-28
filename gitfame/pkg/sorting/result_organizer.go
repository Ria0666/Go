package sorting

import "gitlab.com/slon/shad-go/gitfame/pkg/models"

type ResultOrganizer struct {
	sortMethod string
}

func NewResultOrganizer(method string) *ResultOrganizer {
	return &ResultOrganizer{sortMethod: method}
}

func (ro *ResultOrganizer) GetSortingFunction() func([]models.AuthorStats) []models.AuthorStats {
	switch ro.sortMethod {
	case "commits":
		return SortByCommitActivity
	case "files":
		return SortByFileInvolvement
	case "lines":
		fallthrough
	default:
		return SortByCodeContribution
	}
}

func (ro *ResultOrganizer) ApplySorting(results []models.AuthorStats) []models.AuthorStats {
	sortFunc := ro.GetSortingFunction()
	return sortFunc(results)
}

func OrganizeResults(results []models.AuthorStats, criteria string) []models.AuthorStats {
	organizer := NewResultOrganizer(criteria)
	return organizer.ApplySorting(results)
}
