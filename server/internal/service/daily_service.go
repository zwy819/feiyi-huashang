package service

import (
	"database/sql"
	"errors"
	"strings"
	"time"
	_ "time/tzdata"

	"nonlegacy-garment-3d/server/internal/model"
)

type DailyService struct {
	dailyPickStore *model.DailyPickStore
	garmentStore   *model.GarmentStore
}

func NewDailyService(dailyPickStore *model.DailyPickStore, garmentStore *model.GarmentStore) *DailyService {
	return &DailyService{dailyPickStore: dailyPickStore, garmentStore: garmentStore}
}

var dailyLocation, dailyLocationErr = time.LoadLocation("Asia/Shanghai")

func (s *DailyService) GetDaily() (string, *model.Garment, error) {
	if dailyLocationErr != nil {
		return "", nil, dailyLocationErr
	}
	today := time.Now().In(dailyLocation).Format(time.DateOnly)
	garment, err := s.getDailyForDate(today)
	return today, garment, err
}

func (s *DailyService) getDailyForDate(today string) (*model.Garment, error) {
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
