package database

import (
	"database/sql"

	"nonlegacy-garment-3d/server/seed"
)

func backfillGarmentCovers(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.Exec(`INSERT OR IGNORE INTO data_migrations (name) VALUES ('garment_museum_covers')`)
	if err != nil {
		return err
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if inserted == 0 {
		return nil
	}

	covers, err := seed.GarmentCovers()
	if err != nil {
		return err
	}
	for _, cover := range covers {
		if _, err := tx.Exec(`
			UPDATE garments SET image_url = ?
			WHERE name = ? AND description = ? AND COALESCE(image_url, '') = ''
		`, cover.ImageURL, cover.Name, cover.Description); err != nil {
			return err
		}
	}
	return tx.Commit()
}
