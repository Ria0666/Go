package analysis

import "gitlab.com/slon/shad-go/gitfame/pkg/models"

type DataProcessor struct{}

func NewDataProcessor() *DataProcessor {
	return &DataProcessor{}
}

func (dp *DataProcessor) MergeAuthorData(target, source models.AuthorStats) models.AuthorStats {
	if target.Changesets == nil {
		target.Changesets = make(map[string]int)
	}

	target.FileCount += source.FileCount
	target.CodeLines += source.CodeLines

	for commitID := range source.Changesets {
		target.Changesets[commitID] = 1
	}

	return target
}

func ProcessAuthorCollection(collection models.AuthorCollection) []models.AuthorStats {
	result := make([]models.AuthorStats, 0, len(collection))

	for authorName, stats := range collection {
		stats.AuthorName = authorName
		stats.EditCount = stats.CalculateCommitCount()
		result = append(result, stats)
	}

	return result
}
