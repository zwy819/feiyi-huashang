package seed

import (
	_ "embed"
	"encoding/json"
)

//go:embed catalog.json
var catalogJSON []byte

type GarmentCover struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
}

func GarmentCovers() ([]GarmentCover, error) {
	var covers []GarmentCover
	err := json.Unmarshal(catalogJSON, &covers)
	return covers, err
}
