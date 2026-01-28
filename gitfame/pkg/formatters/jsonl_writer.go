package formatters

import (
	"encoding/json"
	"fmt"

	"gitlab.com/slon/shad-go/gitfame/pkg/models"
)

type JSONLWriter struct{}

func NewJSONLWriter() *JSONLWriter {
	return &JSONLWriter{}
}

func (jw *JSONLWriter) CreateJSONLine(stats models.AuthorStats) (string, error) {
	record := map[string]interface{}{
		"name":    stats.AuthorName,
		"lines":   stats.CodeLines,
		"commits": stats.EditCount,
		"files":   stats.FileCount,
	}

	jsonData, marshalErr := json.Marshal(record)
	if marshalErr != nil {
		return "", fmt.Errorf("JSONL serialization error: %w", marshalErr)
	}

	return string(jsonData), nil
}

func (jw *JSONLWriter) WriteJSONLine(jsonLine string) {
	fmt.Println(jsonLine)
}

func GenerateJSONLOutput(authors []models.AuthorStats) error {
	writer := NewJSONLWriter()

	for _, devStats := range authors {
		jsonLine, createErr := writer.CreateJSONLine(devStats)
		if createErr != nil {
			return createErr
		}
		writer.WriteJSONLine(jsonLine)
	}

	return nil
}
