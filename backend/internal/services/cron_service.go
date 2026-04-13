package services

import (
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/pocketbase/pocketbase"
	"github.com/robfig/cron/v3"

	"fullstack4agents/internal/config"
)

type CronService struct {
	app         *pocketbase.PocketBase
	cfg         *config.Config
	reminderSvc *ReminderService
	logSvc      *ReminderLogService
	notifySvc   *NotificationService
	c           *cron.Cron
}

func NewCronService(app *pocketbase.PocketBase, cfg *config.Config) *CronService {
	return &CronService{
		app:         app,
		cfg:         cfg,
		reminderSvc: NewReminderService(app),
		logSvc:      NewReminderLogService(app),
		notifySvc:   NewNotificationService(cfg),
		c:           cron.New(),
	}
}

func (s *CronService) Start() {
	s.c.AddFunc("* * * * *", s.tick)
	s.c.AddFunc("0 * * * *", s.sweepMissed)
	s.c.Start()
	log.Println("CronService started")
}

func (s *CronService) Stop() {
	s.c.Stop()
}

// tick runs every minute, finds reminders due right now, and sends notifications.
func (s *CronService) tick() {
	now := time.Now()
	currentTime := now.Format("15:04")
	currentDay := dayAbbrev(now.Weekday())

	reminders, err := s.reminderSvc.FindActiveReminders()
	if err != nil {
		log.Printf("[cron] error fetching active reminders: %v", err)
		return
	}

	for _, reminder := range reminders {
		// Check day of week
		if !reminderMatchesDay(reminder.Get("days_of_week"), currentDay) {
			continue
		}

		// Check time
		if reminder.GetString("reminder_time") != currentTime {
			continue
		}

		scheduleID := reminder.GetString("schedule")
		schedule, err := s.app.Dao().FindRecordById("schedules", scheduleID)
		if err != nil {
			log.Printf("[cron] reminder %s: schedule not found: %v", reminder.Id, err)
			continue
		}

		userID := schedule.GetString("user")
		user, err := s.app.Dao().FindRecordById("users", userID)
		if err != nil {
			log.Printf("[cron] reminder %s: user not found: %v", reminder.Id, err)
			continue
		}

		// Prevent duplicate fires on the same day
		todayStr := now.Format("2006-01-02")
		existing, _ := s.logSvc.FindByReminderAndDate(reminder.Id, todayStr)
		if existing != nil {
			continue
		}

		// Create the log record
		token := uuid.New().String()
		scheduledAt := now.Format(time.RFC3339)

		logRecord, err := s.logSvc.Create(map[string]any{
			"reminder":          reminder.Id,
			"user":              userID,
			"scheduled_at":      scheduledAt,
			"status":            "pending",
			"notification_type": "email",
			"response_token":    token,
		})
		if err != nil {
			log.Printf("[cron] reminder %s: failed to create log: %v", reminder.Id, err)
			continue
		}

		pillName := schedule.GetString("pill_name")
		confirmURL := s.cfg.FrontendURL + "/confirm/" + token
		userEmail := user.GetString("email")

		err = s.notifySvc.SendReminderEmail(userEmail, pillName, scheduledAt, confirmURL)
		status := "sent"
		if err != nil {
			log.Printf("[cron] reminder %s: email send error: %v", reminder.Id, err)
			status = "failed_email"
		}

		if updateErr := s.logSvc.UpdateStatus(logRecord.Id, status, ""); updateErr != nil {
			log.Printf("[cron] reminder %s: failed to update log status: %v", reminder.Id, updateErr)
		}
	}
}

// sweepMissed marks any "sent" log older than 1 hour as "missed".
func (s *CronService) sweepMissed() {
	cutoff := time.Now().Add(-1 * time.Hour).Format(time.RFC3339)
	if err := s.logSvc.MarkMissedBefore(cutoff); err != nil {
		log.Printf("[cron] sweepMissed error: %v", err)
	}
}

// dayAbbrev maps time.Weekday to the three-letter abbreviation used in schedules.
func dayAbbrev(d time.Weekday) string {
	return map[time.Weekday]string{
		time.Monday:    "mon",
		time.Tuesday:   "tue",
		time.Wednesday: "wed",
		time.Thursday:  "thu",
		time.Friday:    "fri",
		time.Saturday:  "sat",
		time.Sunday:    "sun",
	}[d]
}

// reminderMatchesDay checks if the current day abbreviation is in the days_of_week JSON field.
func reminderMatchesDay(daysRaw any, currentDay string) bool {
	days, ok := daysRaw.([]interface{})
	if !ok {
		return false
	}
	for _, d := range days {
		if s, ok := d.(string); ok && s == currentDay {
			return true
		}
	}
	return false
}
