package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pocketbase/pocketbase"
	pbmodels "github.com/pocketbase/pocketbase/models"

	"fullstack4agents/internal/models"
	"fullstack4agents/internal/services"
)

type ReminderHandler struct {
	service         *services.ReminderService
	scheduleService *services.ScheduleService
}

func NewReminderHandler(app *pocketbase.PocketBase) *ReminderHandler {
	return &ReminderHandler{
		service:         services.NewReminderService(app),
		scheduleService: services.NewScheduleService(app),
	}
}

func (h *ReminderHandler) List(c *gin.Context) {
	authRecord := c.MustGet("authRecord").(*pbmodels.Record)
	scheduleID := c.Query("schedule_id")

	if scheduleID == "" {
		models.Respond(c, http.StatusBadRequest, "schedule_id query param required", nil)
		return
	}

	// Verify the schedule belongs to the current user
	schedule, err := h.scheduleService.FindByID(scheduleID)
	if err != nil {
		models.Respond(c, http.StatusNotFound, "schedule not found", nil)
		return
	}
	if schedule.GetString("user") != authRecord.Id {
		models.Respond(c, http.StatusForbidden, "forbidden", nil)
		return
	}

	reminders, err := h.service.FindBySchedule(scheduleID)
	if err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to fetch reminders", nil)
		return
	}
	models.Respond(c, http.StatusOK, "ok", reminders)
}

func (h *ReminderHandler) Create(c *gin.Context) {
	authRecord := c.MustGet("authRecord").(*pbmodels.Record)

	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		models.Respond(c, http.StatusBadRequest, "invalid body", nil)
		return
	}

	scheduleID, _ := body["schedule"].(string)
	if scheduleID == "" {
		models.Respond(c, http.StatusBadRequest, "schedule field required", nil)
		return
	}

	// Verify the schedule belongs to the current user
	schedule, err := h.scheduleService.FindByID(scheduleID)
	if err != nil {
		models.Respond(c, http.StatusNotFound, "schedule not found", nil)
		return
	}
	if schedule.GetString("user") != authRecord.Id {
		models.Respond(c, http.StatusForbidden, "forbidden", nil)
		return
	}

	if _, ok := body["is_active"]; !ok {
		body["is_active"] = true
	}

	record, err := h.service.Create(body)
	if err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to create reminder", nil)
		return
	}
	models.Respond(c, http.StatusCreated, "created", record)
}

func (h *ReminderHandler) Update(c *gin.Context) {
	authRecord := c.MustGet("authRecord").(*pbmodels.Record)

	reminder, err := h.service.FindByID(c.Param("id"))
	if err != nil {
		models.Respond(c, http.StatusNotFound, "reminder not found", nil)
		return
	}

	// Verify ownership via schedule
	schedule, err := h.scheduleService.FindByID(reminder.GetString("schedule"))
	if err != nil || schedule.GetString("user") != authRecord.Id {
		models.Respond(c, http.StatusForbidden, "forbidden", nil)
		return
	}

	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		models.Respond(c, http.StatusBadRequest, "invalid body", nil)
		return
	}
	delete(body, "schedule") // prevent moving reminder to another schedule

	updated, err := h.service.Update(reminder.Id, body)
	if err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to update reminder", nil)
		return
	}
	models.Respond(c, http.StatusOK, "updated", updated)
}

func (h *ReminderHandler) Delete(c *gin.Context) {
	authRecord := c.MustGet("authRecord").(*pbmodels.Record)

	reminder, err := h.service.FindByID(c.Param("id"))
	if err != nil {
		models.Respond(c, http.StatusNotFound, "reminder not found", nil)
		return
	}

	schedule, err := h.scheduleService.FindByID(reminder.GetString("schedule"))
	if err != nil || schedule.GetString("user") != authRecord.Id {
		models.Respond(c, http.StatusForbidden, "forbidden", nil)
		return
	}

	if err := h.service.Delete(reminder.Id); err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to delete reminder", nil)
		return
	}
	models.Respond(c, http.StatusOK, "deleted", nil)
}
