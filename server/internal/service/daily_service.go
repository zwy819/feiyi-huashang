package service

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"nonlegacy-garment-3d/server/internal/model"
)

type DailyService struct {
	dailyPickStore *model.DailyPickStore
	garmentStore   *model.GarmentStore
}

func NewDailyService(dailyPickStore *model.DailyPickStore, garmentStore *model.GarmentStore) *DailyService {
	return &DailyService{dailyPickStore: dailyPickStore, garmentStore: garmentStore}
}

func (s *DailyService) GetDaily() (*model.Garment, error) {
	today := time.Now().Format("2006-01-02")

	var previous *model.Garment
	pick, err := s.dailyPickStore.GetByDate(today)
	if err == nil {
		previous, err = s.garmentStore.GetByID(pick.GarmentID)
		if err != nil || hasModel(previous) {
			return previous, err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	garment, err := s.garmentStore.GetRandomForDaily()
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var previousID *int64
	if previous != nil {
		if !hasModel(garment) {
			return previous, nil
		}
		previousID = &previous.ID
	}

	if err := s.dailyPickStore.Save(garment.ID, today, previousID); err != nil {
		return nil, err
	}
	pick, err = s.dailyPickStore.GetByDate(today)
	if err != nil {
		return nil, err
	}
	return s.garmentStore.GetByID(pick.GarmentID)
}

func hasModel(garment *model.Garment) bool {
	return (garment.ModelID != nil && *garment.ModelID > 0) || strings.TrimSpace(garment.ModelURL) != ""
}
