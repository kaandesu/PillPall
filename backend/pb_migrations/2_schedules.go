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

		col := &models.Collection{
			Name: "schedules",
			Type: models.CollectionTypeBase,
			Schema: schema.NewSchema(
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
					Name:     "pill_name",
					Type:     schema.FieldTypeText,
					Required: true,
				},
				&schema.SchemaField{
					Name: "notes",
					Type: schema.FieldTypeText,
				},
				&schema.SchemaField{
					Name: "is_active",
					Type: schema.FieldTypeBool,
				},
			),
			ListRule:   strPtr("user = @request.auth.id"),
			ViewRule:   strPtr("user = @request.auth.id"),
			CreateRule: strPtr("@request.auth.id != ''"),
			UpdateRule: strPtr("user = @request.auth.id"),
			DeleteRule: strPtr("user = @request.auth.id"),
		}

		return dao.SaveCollection(col)
	}, func(db dbx.Builder) error {
		dao := daos.New(db)
		col, _ := dao.FindCollectionByNameOrId("schedules")
		if col != nil {
			return dao.DeleteCollection(col)
		}
		return nil
	})
}

func intPtr(i int) *int { return &i }
