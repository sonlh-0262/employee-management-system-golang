package repositories

import (
	"encoding/json"
	"errors"
	"os"
)

var ErrNotFound = errors.New("record not found")

func loadFromFile(filePath string, target any) error {
	data, err := os.ReadFile(filePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, target)
}

func saveToFile(filePath string, data any) error {
	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, content, 0644)
}
