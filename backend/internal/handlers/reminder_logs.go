package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pocketbase/pocketbase"
	pbmodels "github.com/pocketbase/pocketbase/models"

	"fullstack4agents/internal/models"
	"fullstack4agents/internal/services"
)

type ReminderLogHandler struct {
	logSvc *services.ReminderLogService
}

func NewReminderLogHandler(app *pocketbase.PocketBase) *ReminderLogHandler {
	return &ReminderLogHandler{logSvc: services.NewReminderLogService(app)}
}

func (h *ReminderLogHandler) List(c *gin.Context) {
	authRecord := c.MustGet("authRecord").(*pbmodels.Record)
	logs, err := h.logSvc.FindByUser(authRecord.Id, 90)
	if err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to fetch logs", nil)
		return
	}
	models.Respond(c, http.StatusOK, "ok", logs)
}

// Confirm is a public endpoint (no auth middleware). Called when user clicks the email link.
func (h *ReminderLogHandler) Confirm(c *gin.Context) {
	token := c.Param("token")

	logRecord, err := h.logSvc.FindByToken(token)
	if err != nil || logRecord == nil {
		models.Respond(c, http.StatusNotFound, "token not found", nil)
		return
	}

	if logRecord.GetString("status") == "taken" {
		models.Respond(c, http.StatusOK, "already confirmed", nil)
		return
	}

	if err := h.logSvc.UpdateStatus(logRecord.Id, "taken", time.Now().Format(time.RFC3339)); err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to confirm", nil)
		return
	}
	models.Respond(c, http.StatusOK, "confirmed", nil)
}

// Mark allows an authenticated user to manually mark a log as taken or missed.
func (h *ReminderLogHandler) Mark(c *gin.Context) {
	authRecord := c.MustGet("authRecord").(*pbmodels.Record)

	logRecord, err := h.logSvc.FindByID(c.Param("id"))
	if err != nil {
		models.Respond(c, http.StatusNotFound, "log not found", nil)
		return
	}
	if logRecord.GetString("user") != authRecord.Id {
		models.Respond(c, http.StatusForbidden, "forbidden", nil)
		return
	}

	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		models.Respond(c, http.StatusBadRequest, "invalid body", nil)
		return
	}
	if body.Status != "taken" && body.Status != "missed" {
		models.Respond(c, http.StatusBadRequest, "status must be 'taken' or 'missed'", nil)
		return
	}

	if err := h.logSvc.UpdateStatus(logRecord.Id, body.Status, time.Now().Format(time.RFC3339)); err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to update", nil)
		return
	}
	models.Respond(c, http.StatusOK, "updated", nil)
}
