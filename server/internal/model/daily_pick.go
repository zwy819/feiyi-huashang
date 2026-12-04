package model

import (
	"database/sql"
	"time"
)

type DailyPick struct {
	ID        int64     `json:"id"`
	GarmentID int64     `json:"garment_id"`
	PickDate  string    `json:"pick_date"`
	CreatedAt time.Time `json:"created_at"`
}

type DailyPickStore struct {
	db *sql.DB
}

func NewDailyPickStore(db *sql.DB) *DailyPickStore {
	return &DailyPickStore{db: db}
}

func (s *DailyPickStore) GetByDate(date string) (*DailyPick, error) {
	dp := &DailyPick{}
	err := s.db.QueryRow(
		"SELECT id, garment_id, pick_date, created_at FROM daily_picks WHERE pick_date = ?",
		date,
	).Scan(&dp.ID, &dp.GarmentID, &dp.PickDate, &dp.CreatedAt)
	if err != nil {
		return nil, err
	}
	return dp, nil
}

func (s *DailyPickStore) Save(garmentID int64, date string, previousGarmentID *int64) error {
	_, err := s.db.Exec(
		`INSERT INTO daily_picks (garment_id, pick_date) VALUES (?, ?)
		ON CONFLICT(pick_date) DO UPDATE SET garment_id = excluded.garment_id
		WHERE daily_picks.garment_id = ?`,
		garmentID, date, previousGarmentID,
	)
	return err
}
