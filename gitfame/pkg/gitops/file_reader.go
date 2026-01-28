package gitops

import (
	"os/exec"
	_ "strconv"
	"strings"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type FileHistoryReader struct {
	config *models.ScanSettings
}

func NewFileHistoryReader(cfg *models.ScanSettings) *FileHistoryReader {
	return &FileHistoryReader{config: cfg}
}

func (fr *FileHistoryReader) ExtractFileContributions(filepath string) (map[string]models.AuthorStats, error) {
	cmd := exec.Command("git", "blame", "--line-porcelain", filepath, fr.config.VersionRef)
	cmd.Dir = fr.config.CodebasePath
	outputBytes, cmdErr := cmd.Output()
	if cmdErr != nil {
		return nil, cmdErr
	}

	blameOutput := string(outputBytes)

	if len(strings.TrimSpace(blameOutput)) == 0 {
		return fr.getFallbackFileInfo(filepath)
	}

	return fr.parseBlameOutput(blameOutput)
}

func (fr *FileHistoryReader) getFallbackFileInfo(filepath string) (map[string]models.AuthorStats, error) {
	cmd := exec.Command("git", "log", "--format=%H %an", "-1", fr.config.VersionRef, "--", filepath)
	cmd.Dir = fr.config.CodebasePath
	logOutput, cmdErr := cmd.Output()
	if cmdErr != nil {
		return nil, cmdErr
	}

	logLines := strings.Split(strings.TrimSpace(string(logOutput)), "\n")
	contributors := make(map[string]models.AuthorStats)

	for _, logEntry := range logLines {
		if len(logEntry) < 42 {
			continue
		}
		commitID := logEntry[:40]
		authorName := logEntry[41:]

		contributors[authorName] = models.AuthorStats{
			AuthorName: authorName,
			CodeLines:  0,
			Changesets: map[string]int{commitID: 1},
			FileCount:  1,
		}
	}

	return contributors, nil
}

func (fr *FileHistoryReader) parseBlameOutput(blameText string) (map[string]models.AuthorStats, error) {
	lines := strings.Split(blameText, "\n")
	authorField := "author"
	if fr.config.TrackCommitters {
		authorField = "committer"
	}

	commitLineCounts := make(map[string]int)
	commitToAuthor := make(map[string]string)

	var activeCommit string

	for _, lineContent := range lines {
		lineContent = strings.TrimRight(lineContent, "\r")

		if lineContent == "" {
			continue
		}

		if strings.HasPrefix(lineContent, "\t") {
			if activeCommit != "" {
				commitLineCounts[activeCommit]++
			}
			continue
		}

		parts := strings.Fields(lineContent)
		if len(parts) == 0 {
			continue
		}

		if len(parts) >= 4 && isCommitHash(parts[0]) {
			activeCommit = parts[0]
			continue
		}

		if parts[0] == authorField {
			if _, exists := commitToAuthor[activeCommit]; !exists {
				fullLine := strings.TrimPrefix(lineContent, authorField+" ")
				commitToAuthor[activeCommit] = fullLine
			}
		}
	}

	return fr.aggregateAuthorData(commitLineCounts, commitToAuthor), nil
}

func isCommitHash(s string) bool {
	if len(s) != 40 {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func (fr *FileHistoryReader) aggregateAuthorData(lineCounts map[string]int, authors map[string]string) map[string]models.AuthorStats {
	result := make(map[string]models.AuthorStats)

	for commitHash, author := range authors {
		stats := result[author]
		if stats.Changesets == nil {
			stats.Changesets = make(map[string]int)
		}
		stats.Changesets[commitHash] = 1
		stats.CodeLines += lineCounts[commitHash]
		result[author] = stats
	}

	return result
}

func ReadFileHistory(filepath string, cfg *models.ScanSettings) (map[string]models.AuthorStats, error) {
	reader := NewFileHistoryReader(cfg)
	return reader.ExtractFileContributions(filepath)
}
