package filters

import (
	"path/filepath"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type LanguageDetector struct {
	config *models.ScanSettings
}

func NewLanguageDetector(cfg *models.ScanSettings) *LanguageDetector {
	return &LanguageDetector{config: cfg}
}

func (ld *LanguageDetector) HasLanguageFilters() bool {
	return len(ld.config.AllowLanguages) > 0
}

func (ld *LanguageDetector) ExtractExtension(filename string) string {
	return filepath.Ext(filename)
}

func (ld *LanguageDetector) getLanguageExtensions(langName string) []string {
	registry := models.GetLanguageRegistry()
	if !registry.IsLoaded() {
		if loadErr := registry.LoadLanguageData(); loadErr != nil {
			return nil
		}
	}
	return registry.GetExtensionsForLanguage(langName)
}

func (ld *LanguageDetector) IsLanguageMatch(langName, fileExt string) bool {
	langExtensions := ld.getLanguageExtensions(langName)
	if langExtensions == nil {
		return false
	}

	for _, ext := range langExtensions {
		if ext == fileExt {
			return true
		}
	}
	return false
}

func (ld *LanguageDetector) ShouldIncludeByLanguage(filename string) bool {
	if !ld.HasLanguageFilters() {
		return true
	}

	fileExt := ld.ExtractExtension(filename)

	for _, language := range ld.config.AllowLanguages {
		if ld.IsLanguageMatch(language, fileExt) {
			return true
		}
	}
	return false
}

func HasLanguageFilter(cfg *models.ScanSettings, filename string) bool {
	detector := NewLanguageDetector(cfg)
	return !detector.ShouldIncludeByLanguage(filename)
}
