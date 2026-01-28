package filters

import (
	"path/filepath"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type ExtensionValidator struct {
	config *models.ScanSettings
}

func NewExtensionValidator(cfg *models.ScanSettings) *ExtensionValidator {
	return &ExtensionValidator{config: cfg}
}

func (ev *ExtensionValidator) HasExtensionRules() bool {
	return len(ev.config.AllowExtensions) > 0
}

func (ev *ExtensionValidator) GetFileExtension(filename string) string {
	return filepath.Ext(filename)
}

func (ev *ExtensionValidator) IsExtensionPermitted(fileExt string) bool {
	for _, allowedExt := range ev.config.AllowExtensions {
		if allowedExt == fileExt {
			return true
		}
	}
	return false
}

func (ev *ExtensionValidator) ShouldIncludeByExtension(filename string) bool {
	if !ev.HasExtensionRules() {
		return true
	}

	fileExt := ev.GetFileExtension(filename)
	return ev.IsExtensionPermitted(fileExt)
}

func HasExtensionFilter(cfg *models.ScanSettings, filename string) bool {
	if len(cfg.AllowExtensions) == 0 {
		return false
	}
	validator := NewExtensionValidator(cfg)
	return !validator.ShouldIncludeByExtension(filename)
}
