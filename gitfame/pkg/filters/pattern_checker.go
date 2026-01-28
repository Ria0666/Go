package filters

import (
	"path"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type PatternFilter struct {
	config *models.ScanSettings
}

func NewPatternFilter(cfg *models.ScanSettings) *PatternFilter {
	return &PatternFilter{config: cfg}
}

func (pf *PatternFilter) HasSkipPatterns() bool {
	return len(pf.config.SkipPatterns) > 0
}

func (pf *PatternFilter) CheckPatternMatch(pattern, filename string) bool {
	matches, matchErr := path.Match(pattern, filename)
	if matchErr != nil {
		return true
	}
	return matches
}

func (pf *PatternFilter) IsFileExcluded(filename string) bool {
	for _, pattern := range pf.config.SkipPatterns {
		if pf.CheckPatternMatch(pattern, filename) {
			return true
		}
	}
	return false
}

func IsExcluded(cfg *models.ScanSettings, filename string) bool {
	if len(cfg.SkipPatterns) == 0 {
		return false
	}
	filter := NewPatternFilter(cfg)
	return filter.IsFileExcluded(filename)
}
