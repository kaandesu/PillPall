package services

import (
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

type ScheduleService struct {
	app *pocketbase.PocketBase
}

func NewScheduleService(app *pocketbase.PocketBase) *ScheduleService {
	return &ScheduleService{app: app}
}

func (s *ScheduleService) FindByUser(userID string) ([]*models.Record, error) {
	return s.app.Dao().FindRecordsByFilter(
		"schedules", "user = {:user}", "-created", 100, 0,
		map[string]any{"user": userID},
	)
}

func (s *ScheduleService) FindByID(id string) (*models.Record, error) {
	return s.app.Dao().FindRecordById("schedules", id)
}

func (s *ScheduleService) Create(data map[string]any) (*models.Record, error) {
	col, err := s.app.Dao().FindCollectionByNameOrId("schedules")
	if err != nil {
		return nil, err
	}
	record := models.NewRecord(col)
	for k, v := range data {
		record.Set(k, v)
	}
	return record, s.app.Dao().SaveRecord(record)
}

func (s *ScheduleService) Update(id string, data map[string]any) (*models.Record, error) {
	record, err := s.app.Dao().FindRecordById("schedules", id)
	if err != nil {
		return nil, err
	}
	for k, v := range data {
		record.Set(k, v)
	}
	return record, s.app.Dao().SaveRecord(record)
}

func (s *ScheduleService) Delete(id string) error {
	record, err := s.app.Dao().FindRecordById("schedules", id)
	if err != nil {
		return err
	}
	return s.app.Dao().DeleteRecord(record)
}
