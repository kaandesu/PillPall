package migrations

import (
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/daos"
	m "github.com/pocketbase/pocketbase/migrations"
	"github.com/pocketbase/pocketbase/models/schema"
)

func init() {
	m.Register(func(db dbx.Builder) error {
		dao := daos.New(db)

		col, err := dao.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}

		col.Schema.AddField(&schema.SchemaField{
			Name: "phone",
			Type: schema.FieldTypeText,
		})

		return dao.SaveCollection(col)
	}, func(db dbx.Builder) error {
		dao := daos.New(db)
		col, err := dao.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		field := col.Schema.GetFieldByName("phone")
		if field != nil {
			col.Schema.RemoveField(field.Id)
		}
		return dao.SaveCollection(col)
	})
}
