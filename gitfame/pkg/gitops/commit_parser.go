package gitops

import (
	"strconv"
	"strings"
)

type CommitParser struct{}

func NewCommitParser() *CommitParser {
	return &CommitParser{}
}

func (cp *CommitParser) ParseCommitHash(line string) string {
	fields := splitFields(line)
	if len(fields) >= 4 {
		return fields[0]
	}
	return ""
}

func (cp *CommitParser) ParseLineCount(line string) int {
	fields := splitFields(line)
	if len(fields) >= 4 {
		if count, err := strconv.Atoi(fields[3]); err == nil {
			return count
		}
	}
	return 0
}

func (cp *CommitParser) ParseAuthor(line string, fieldType string) string {
	if strings.HasPrefix(line, fieldType+" ") {
		return strings.TrimPrefix(line, fieldType+" ")
	}
	return ""
}

func splitFields(line string) []string {
	return strings.Fields(line)
}
