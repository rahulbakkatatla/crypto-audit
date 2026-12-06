package report

import (
	"encoding/json"
	"os"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
)

// WriteJSON serializes the report to path (pretty-printed).
func WriteJSON(r model.Report, path string) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
