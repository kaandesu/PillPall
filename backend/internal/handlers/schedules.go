package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pocketbase/pocketbase"
	pbmodels "github.com/pocketbase/pocketbase/models"

	"fullstack4agents/internal/models"
	"fullstack4agents/internal/services"
)

type ScheduleHandler struct {
	service *services.ScheduleService
}

func NewScheduleHandler(app *pocketbase.PocketBase) *ScheduleHandler {
	return &ScheduleHandler{service: services.NewScheduleService(app)}
}

func (h *ScheduleHandler) List(c *gin.Context) {
	authRecord := c.MustGet("authRecord").(*pbmodels.Record)
	schedules, err := h.service.FindByUser(authRecord.Id)
	if err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to fetch schedules", nil)
		return
	}
	models.Respond(c, http.StatusOK, "ok", schedules)
}

func (h *ScheduleHandler) Create(c *gin.Context) {
	authRecord := c.MustGet("authRecord").(*pbmodels.Record)

	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		models.Respond(c, http.StatusBadRequest, "invalid body", nil)
		return
	}

	// Always set user from auth token, never from body
	body["user"] = authRecord.Id
	// Default is_active to true if not provided
	if _, ok := body["is_active"]; !ok {
		body["is_active"] = true
	}

	record, err := h.service.Create(body)
	if err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to create schedule", nil)
		return
	}
	models.Respond(c, http.StatusCreated, "created", record)
}

func (h *ScheduleHandler) Update(c *gin.Context) {
	authRecord := c.MustGet("authRecord").(*pbmodels.Record)

	record, err := h.service.FindByID(c.Param("id"))
	if err != nil {
		models.Respond(c, http.StatusNotFound, "schedule not found", nil)
		return
	}
	if record.GetString("user") != authRecord.Id {
		models.Respond(c, http.StatusForbidden, "forbidden", nil)
		return
	}

	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		models.Respond(c, http.StatusBadRequest, "invalid body", nil)
		return
	}
	// Prevent user field from being changed via body
	delete(body, "user")

	updated, err := h.service.Update(record.Id, body)
	if err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to update schedule", nil)
		return
	}
	models.Respond(c, http.StatusOK, "updated", updated)
}

func (h *ScheduleHandler) Delete(c *gin.Context) {
	authRecord := c.MustGet("authRecord").(*pbmodels.Record)

	record, err := h.service.FindByID(c.Param("id"))
	if err != nil {
		models.Respond(c, http.StatusNotFound, "schedule not found", nil)
		return
	}
	if record.GetString("user") != authRecord.Id {
		models.Respond(c, http.StatusForbidden, "forbidden", nil)
		return
	}

	if err := h.service.Delete(record.Id); err != nil {
		models.Respond(c, http.StatusInternalServerError, "failed to delete schedule", nil)
		return
	}
	models.Respond(c, http.StatusOK, "deleted", nil)
}
