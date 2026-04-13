package services

import (
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/models"
)

type ReminderLogService struct {
	app *pocketbase.PocketBase
}

func NewReminderLogService(app *pocketbase.PocketBase) *ReminderLogService {
	return &ReminderLogService{app: app}
}

func (s *ReminderLogService) FindByUser(userID string, limit int) ([]*models.Record, error) {
	return s.app.Dao().FindRecordsByFilter(
		"reminder_logs", "user = {:user}", "-scheduled_at", limit, 0,
		map[string]any{"user": userID},
	)
}

func (s *ReminderLogService) FindByToken(token string) (*models.Record, error) {
	records, err := s.app.Dao().FindRecordsByFilter(
		"reminder_logs", "response_token = {:token}", "-created", 1, 0,
		map[string]any{"token": token},
	)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}
	return records[0], nil
}

// FindByReminderAndDate checks if a log already exists for a given reminder on a given date (YYYY-MM-DD).
// Used by the cron service to prevent duplicate notifications in the same minute.
func (s *ReminderLogService) FindByReminderAndDate(reminderID, date string) (*models.Record, error) {
	// scheduled_at is stored as RFC3339, so filter using LIKE for the date prefix
	records, err := s.app.Dao().FindRecordsByFilter(
		"reminder_logs",
		"reminder = {:reminder} && scheduled_at >= {:dateStart} && scheduled_at <= {:dateEnd}",
		"-created", 1, 0,
		map[string]any{
			"reminder":  reminderID,
			"dateStart": date + "T00:00:00Z",
			"dateEnd":   date + "T23:59:59Z",
		},
	)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}
	return records[0], nil
}

// Create inserts a new reminder_log. Called only by the cron service (server-side bypass of CreateRule nil).
func (s *ReminderLogService) Create(data map[string]any) (*models.Record, error) {
	col, err := s.app.Dao().FindCollectionByNameOrId("reminder_logs")
	if err != nil {
		return nil, err
	}
	record := models.NewRecord(col)
	for k, v := range data {
		record.Set(k, v)
	}
	return record, s.app.Dao().SaveRecord(record)
}

func (s *ReminderLogService) FindByID(id string) (*models.Record, error) {
	return s.app.Dao().FindRecordById("reminder_logs", id)
}

func (s *ReminderLogService) UpdateStatus(id, status, respondedAt string) error {
	record, err := s.app.Dao().FindRecordById("reminder_logs", id)
	if err != nil {
		return err
	}
	record.Set("status", status)
	if respondedAt != "" {
		record.Set("responded_at", respondedAt)
	}
	return s.app.Dao().SaveRecord(record)
}

// MarkMissedBefore marks all "sent" logs whose scheduled_at is before the cutoff time as "missed".
func (s *ReminderLogService) MarkMissedBefore(cutoff string) error {
	records, err := s.app.Dao().FindRecordsByFilter(
		"reminder_logs",
		"status = 'sent' && scheduled_at < {:cutoff}",
		"-created", 500, 0,
		map[string]any{"cutoff": cutoff},
	)
	if err != nil {
		return err
	}
	for _, r := range records {
		r.Set("status", "missed")
		if err := s.app.Dao().SaveRecord(r); err != nil {
			return err
		}
	}
	return nil
}
