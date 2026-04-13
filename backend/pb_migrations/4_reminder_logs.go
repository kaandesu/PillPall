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

		reminderCol, err := dao.FindCollectionByNameOrId("reminders")
		if err != nil {
			return err
		}

		col := &models.Collection{
			Name: "reminder_logs",
			Type: models.CollectionTypeBase,
			Schema: schema.NewSchema(
				&schema.SchemaField{
					Name:     "reminder",
					Type:     schema.FieldTypeRelation,
					Required: true,
					Options: &schema.RelationOptions{
						CollectionId: reminderCol.Id,
						MaxSelect:    intPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "user",
					Type:     schema.FieldTypeRelation,
					Required: true,
					Options: &schema.RelationOptions{
						CollectionId: "_pb_users_auth_",
						MaxSelect:    intPtr(1),
					},
				},
				&schema.SchemaField{
					Name:     "scheduled_at",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name:     "status",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name: "notification_type",
					Type: schema.FieldTypeText,
				},
				&schema.SchemaField{
					Name: "response_token",
					Type: schema.FieldTypeText,
				},
				&schema.SchemaField{
					Name: "responded_at",
					Type: schema.FieldTypeText,
				},
			),
			// CreateRule nil = admin/server only; users never POST logs directly
			ListRule:   strPtr("user = @request.auth.id"),
			ViewRule:   strPtr("user = @request.auth.id"),
			CreateRule: nil,
			UpdateRule: strPtr("user = @request.auth.id"),
			DeleteRule: nil,
		}

		return dao.SaveCollection(col)
	}, func(db dbx.Builder) error {
		dao := daos.New(db)
		col, _ := dao.FindCollectionByNameOrId("reminder_logs")
		if col != nil {
			return dao.DeleteCollection(col)
		}
		return nil
	})
}
