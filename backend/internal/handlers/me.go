package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/pocketbase/pocketbase"
	pbmodels "github.com/pocketbase/pocketbase/models"

	"fullstack4agents/internal/models"
)

func GetMe(app *pocketbase.PocketBase) gin.HandlerFunc {
	return func(c *gin.Context) {
		record := c.MustGet("authRecord").(*pbmodels.Record)
		models.Respond(c, http.StatusOK, "ok", map[string]any{
			"id":    record.Id,
			"email": record.GetString("email"),
			"name":  record.GetString("name"),
			"phone": record.GetString("phone"),
		})
	}
}

func UpdateMe(app *pocketbase.PocketBase) gin.HandlerFunc {
	return func(c *gin.Context) {
		record := c.MustGet("authRecord").(*pbmodels.Record)

		var body struct {
			Name  string `json:"name"`
			Phone string `json:"phone"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			models.Respond(c, http.StatusBadRequest, "invalid body", nil)
			return
		}

		if body.Name != "" {
			record.Set("name", body.Name)
		}
		if body.Phone != "" {
			record.Set("phone", body.Phone)
		}

		if err := app.Dao().SaveRecord(record); err != nil {
			models.Respond(c, http.StatusInternalServerError, "failed to update profile", nil)
			return
		}
		models.Respond(c, http.StatusOK, "updated", map[string]any{
			"id":    record.Id,
			"email": record.GetString("email"),
			"name":  record.GetString("name"),
			"phone": record.GetString("phone"),
		})
	}
}
