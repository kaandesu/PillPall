package services

import (
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

type ReminderService struct {
	app *pocketbase.PocketBase
}

func NewReminderService(app *pocketbase.PocketBase) *ReminderService {
	return &ReminderService{app: app}
}

func (s *ReminderService) FindBySchedule(scheduleID string) ([]*models.Record, error) {
	return s.app.Dao().FindRecordsByFilter(
		"reminders", "schedule = {:schedule}", "-created", 100, 0,
		map[string]any{"schedule": scheduleID},
	)
}

// FindActiveReminders returns all reminders across all users that are active.
// Used by the cron service to determine which reminders should fire right now.
func (s *ReminderService) FindActiveReminders() ([]*models.Record, error) {
	return s.app.Dao().FindRecordsByFilter(
		"reminders", "is_active = true", "-created", 1000, 0,
	)
}

func (s *ReminderService) FindByID(id string) (*models.Record, error) {
	return s.app.Dao().FindRecordById("reminders", id)
}

func (s *ReminderService) Create(data map[string]any) (*models.Record, error) {
	col, err := s.app.Dao().FindCollectionByNameOrId("reminders")
	if err != nil {
		return nil, err
	}
	record := models.NewRecord(col)
	for k, v := range data {
		record.Set(k, v)
	}
	return record, s.app.Dao().SaveRecord(record)
}

func (s *ReminderService) Update(id string, data map[string]any) (*models.Record, error) {
	record, err := s.app.Dao().FindRecordById("reminders", id)
	if err != nil {
		return nil, err
	}
	for k, v := range data {
		record.Set(k, v)
	}
	return record, s.app.Dao().SaveRecord(record)
}

func (s *ReminderService) Delete(id string) error {
	record, err := s.app.Dao().FindRecordById("reminders", id)
	if err != nil {
		return err
	}
	return s.app.Dao().DeleteRecord(record)
}
