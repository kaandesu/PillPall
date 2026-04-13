package migrations

import (
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/daos"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/models/schema"
)

func init() {
	m.Register(func(db dbx.Builder) error {
		dao := daos.New(db)

		// We need the schedules collection ID to set up the relation
		scheduleCol, err := dao.FindCollectionByNameOrId("schedules")
		if err != nil {
			return err
		}

		col := &models.Collection{
			Name: "reminders",
			Type: models.CollectionTypeBase,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "schedule",
					Type:     schema.FieldTypeRelation,
					Required: true,
					Options: &schema.RelationOptions{
						CollectionId: scheduleCol.Id,
						MaxSelect:    intPtr(1),
					},
				},
				&schema.SchemaField{
					Name: "days_of_week",
					Type: schema.FieldTypeJson,
				},
				&schema.SchemaField{
					Name:     "reminder_time",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name: "is_active",
					Type: schema.FieldTypeBool,
				},
			),
			ListRule:   strPtr("schedule.user = @request.auth.id"),
			ViewRule:   strPtr("schedule.user = @request.auth.id"),
			CreateRule: strPtr("@request.auth.id != ''"),
			UpdateRule: strPtr("schedule.user = @request.auth.id"),
			DeleteRule: strPtr("schedule.user = @request.auth.id"),
		}

		return dao.SaveCollection(col)
	}, func(db dbx.Builder) error {
		dao := daos.New(db)
		col, _ := dao.FindCollectionByNameOrId("reminders")
		if col != nil {
			return dao.DeleteCollection(col)
		}
		return nil
	})
}
