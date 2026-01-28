package filters

import (
	"path"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type RestrictionChecker struct {
	config *models.ScanSettings
}

func NewRestrictionChecker(cfg *models.ScanSettings) *RestrictionChecker {
	return &RestrictionChecker{config: cfg}
}

func (rc *RestrictionChecker) HasKeepPatterns() bool {
	return len(rc.config.KeepPatterns) > 0
}

func (rc *RestrictionChecker) CheckPatternInclusion(pattern, filename string) bool {
	matches, matchErr := path.Match(pattern, filename)
	if matchErr != nil {
		return false
	}
	return matches
}

func (rc *RestrictionChecker) ShouldKeepFile(filename string) bool {
	if !rc.HasKeepPatterns() {
		return true
	}

	for _, pattern := range rc.config.KeepPatterns {
		if rc.CheckPatternInclusion(pattern, filename) {
			return true
		}
	}
	return false
}

func IsRestricted(cfg *models.ScanSettings, filename string) bool {
	checker := NewRestrictionChecker(cfg)
	return !checker.ShouldKeepFile(filename)
}
