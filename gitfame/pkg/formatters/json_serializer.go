package formatters

import (
	"encoding/json"
	"fmt"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type JSONSerializer struct {
	firstItem bool
}

func NewJSONSerializer() *JSONSerializer {
	return &JSONSerializer{firstItem: true}
}

func (js *JSONSerializer) BeginArray() {
	fmt.Print("[")
}

func (js *JSONSerializer) SerializeAuthor(stats models.AuthorStats) error {
	authorData := struct {
		Name    string `json:"name"`
		Lines   int    `json:"lines"`
		Commits int    `json:"commits"`
		Files   int    `json:"files"`
	}{
		Name:    stats.AuthorName,
		Lines:   stats.CodeLines,
		Commits: stats.EditCount,
		Files:   stats.FileCount,
	}

	jsonBytes, marshalErr := json.Marshal(authorData)
	if marshalErr != nil {
		return fmt.Errorf("JSON encoding failed: %w", marshalErr)
	}

	if !js.firstItem {
		fmt.Print(",")
	}
	fmt.Print(string(jsonBytes))
	js.firstItem = false

	return nil
}

func (js *JSONSerializer) EndArray() {
	fmt.Println("]")
}

func GenerateJSONOutput(authors []models.AuthorStats) error {
	serializer := NewJSONSerializer()
	serializer.BeginArray()

	for _, devStats := range authors {
		if serializeErr := serializer.SerializeAuthor(devStats); serializeErr != nil {
			return serializeErr
		}
	}

	serializer.EndArray()
	return nil
}
