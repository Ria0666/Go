package models

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
)

type LanguageRegistry struct {
	extensionMap map[string][]string
	loadMutex    sync.RWMutex
	isLoaded     bool
}

var globalRegistry *LanguageRegistry
var registryInit sync.Once

func GetLanguageRegistry() *LanguageRegistry {
	registryInit.Do(func() {
		globalRegistry = &LanguageRegistry{
			extensionMap: make(map[string][]string),
			isLoaded:     false,
		}
	})
	return globalRegistry
}

func (lr *LanguageRegistry) IsLoaded() bool {
	lr.loadMutex.RLock()
	defer lr.loadMutex.RUnlock()
	return lr.isLoaded
}

func (lr *LanguageRegistry) LoadLanguageData() error {
	lr.loadMutex.Lock()
	defer lr.loadMutex.Unlock()

	if lr.isLoaded {
		return nil
	}

	fileContent, readErr := os.ReadFile("../../configs/language_extensions.json")
	if readErr != nil {
		return readErr
	}

	var languageSpecs []LangSpec
	if unmarshalErr := json.Unmarshal(fileContent, &languageSpecs); unmarshalErr != nil {
		return unmarshalErr
	}

	lr.buildExtensionMapping(languageSpecs)
	lr.isLoaded = true
	return nil
}

func (lr *LanguageRegistry) buildExtensionMapping(specs []LangSpec) {
	for _, spec := range specs {
		lr.extensionMap[strings.ToLower(spec.LangName)] = spec.FileSuffixes
	}
}

func (lr *LanguageRegistry) GetExtensionsForLanguage(lang string) []string {
	lr.loadMutex.RLock()
	defer lr.loadMutex.RUnlock()
	return lr.extensionMap[strings.ToLower(lang)]
}
