package seed

import (
	_ "embed"
	"encoding/json"

	"nonlegacy-garment-3d/server/internal/model"
)

//go:embed catalog.json
var catalogJSON []byte

type Exhibit struct {
	model.Garment
	ModelFile string `json:"model_file"`
}

func Catalog() ([]Exhibit, error) {
	var exhibits []Exhibit
	err := json.Unmarshal(catalogJSON, &exhibits)
	return exhibits, err
}
