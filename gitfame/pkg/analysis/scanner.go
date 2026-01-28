package analysis

import (
	"os/exec"
	"strings"

	"gitlab.com/slon/shad-go/gitfame/pkg/filters"
	"gitlab.com/slon/shad-go/gitfame/pkg/gitops"
	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type CodebaseScanner struct {
	config *models.ScanSettings
}

func NewCodebaseScanner(cfg *models.ScanSettings) *CodebaseScanner {
	return &CodebaseScanner{config: cfg}
}

func (cs *CodebaseScanner) ListTrackedFiles() ([]string, error) {
	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", cs.config.VersionRef)
	cmd.Dir = cs.config.CodebasePath
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	if len(out) == 0 {
		return nil, nil
	}

	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}

func (cs *CodebaseScanner) ShouldScanFile(filename string) bool {
	if filters.IsExcluded(cs.config, filename) {
		return false
	}
	if filters.IsRestricted(cs.config, filename) {
		return false
	}
	if filters.HasExtensionFilter(cs.config, filename) {
		return false
	}
	if filters.HasLanguageFilter(cs.config, filename) {
		return false
	}
	return true
}

func ScanCodebase(cfg *models.ScanSettings) ([]models.AuthorStats, error) {
	scanner := NewCodebaseScanner(cfg)

	filelist, err := scanner.ListTrackedFiles()
	if err != nil {
		return nil, err
	}

	authorData := make(models.AuthorCollection)

	for _, filepath := range filelist {
		if !scanner.ShouldScanFile(filepath) {
			continue
		}

		fileContribs, err := gitops.ReadFileHistory(filepath, cfg)
		if err != nil {
			return nil, err
		}

		for authorName, stats := range fileContribs {
			normalizedName := normalizeAuthorName(authorName)

			existing, exists := authorData[normalizedName]
			if !exists {
				existing.Changesets = make(map[string]int)
				existing.AuthorName = authorName
			} else if strings.Contains(authorName, "\t") && !strings.Contains(existing.AuthorName, "\t") {
				existing.AuthorName = authorName
			}
			existing.FileCount++
			existing.CodeLines += stats.CodeLines

			for changeset := range stats.Changesets {
				existing.Changesets[changeset] = 1
			}

			authorData[normalizedName] = existing
		}
	}

	return convertToAuthorList(authorData), nil
}

func normalizeAuthorName(name string) string {
	return strings.ReplaceAll(name, "\t", " ")
}

func convertToAuthorList(authors models.AuthorCollection) []models.AuthorStats {
	result := make([]models.AuthorStats, 0, len(authors))
	for _, stats := range authors {
		stats.EditCount = len(stats.Changesets)
		result = append(result, stats)
	}
	return result
}
