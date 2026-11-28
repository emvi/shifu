package collection

import (
	"errors"
	"testing"

	"github.com/emvi/shifu/pkg/admin/db"
	"github.com/emvi/shifu/pkg/cfg"
	"github.com/stretchr/testify/assert"
)

func setupDB(t *testing.T) {
	baseDir := cfg.Get().BaseDir
	cfg.Get().BaseDir = t.TempDir()
	cfg.Get().UI.AdminPassword = "admin"
	db.Connect()
	t.Cleanup(func() {
		db.Disconnect()
		cfg.Get().BaseDir = baseDir
	})
}

func TestCollection(t *testing.T) {
	setupDB(t)
	assert.NoError(t, Create("category", "Categories"))
	assert.NoError(t, Create("product", "Products"))
	exists, err := Exists("product")
	assert.NoError(t, err)
	assert.True(t, exists)
	category, err := Get("category")
	assert.NoError(t, err)
	assert.NoError(t, AddColumn(category, Column{Name: "title", Type: TypeText, Required: true, Unique: true}))
	product, err := Get("product")
	assert.NoError(t, err)
	assert.NoError(t, AddColumn(product, Column{Name: "name", Type: TypeText, Required: true}))
	assert.NoError(t, AddColumn(product, Column{Name: "price", Type: TypeReal}))
	assert.NoError(t, AddColumn(product, Column{Name: "active", Type: TypeBoolean}))
	assert.NoError(t, AddColumn(product, Column{Name: "category", Type: TypeReference, Reference: "category"}))
	assert.Error(t, AddColumn(product, Column{Name: "id", Type: TypeText}))
	assert.Error(t, AddColumn(product, Column{Name: `x" TEXT); DROP TABLE "user"; --`, Type: TypeText}))
	assert.Error(t, AddColumn(product, Column{Name: "ref", Type: TypeReference, Reference: "missing"}))
	product, _ = Get("product")
	category, _ = Get("category")
	assert.Len(t, product.Columns, 4)

	catID, errs, err := SaveRow(category, 0, map[string]string{"title": "Shoes"})
	assert.NoError(t, err)
	assert.Empty(t, errs)
	_, errs, err = SaveRow(category, 0, map[string]string{"title": "Shoes"})
	assert.NoError(t, err)
	assert.Equal(t, "db_error_not_unique", errs["title"])
	_, errs, _ = SaveRow(category, 0, map[string]string{})
	assert.Equal(t, "db_error_value_required", errs["title"])

	_, errs, _ = SaveRow(product, 0, map[string]string{"name": "Sneaker", "category": "999"})
	assert.Equal(t, "db_error_reference_row_invalid", errs["category"])
	_, errs, _ = SaveRow(product, 0, map[string]string{"name": "Sneaker", "price": "abc"})
	assert.Equal(t, "db_error_value_invalid", errs["price"])

	for i, name := range []string{"Sneaker", "Boot", "Sandal"} {
		_, errs, err = SaveRow(product, 0, map[string]string{
			"name":     name,
			"price":    []string{"49.9", "120", "19,5"}[i],
			"active":   []string{"on", "", "on"}[i],
			"category": "1",
		})
		assert.NoError(t, err)
		assert.Empty(t, errs)
	}

	rows, err := Find(product, Query{
		Where: []Condition{{Column: "active", Value: true}, {Column: "price", Op: "lt", Value: "100"}},
		Order: ParseOrder("-price"),
	})
	assert.NoError(t, err)
	assert.Len(t, rows, 2)
	assert.Equal(t, "Sneaker", rows[0]["name"])
	assert.Equal(t, 49.9, rows[0]["price"])
	assert.Equal(t, true, rows[0]["active"])
	assert.Equal(t, catID, rows[0]["category"])

	rows, err = Find(product, Query{Where: []Condition{{Column: "name", Op: "in", Value: []string{"Boot", "Sandal"}}}})
	assert.NoError(t, err)
	assert.Len(t, rows, 2)

	// values are always bound as parameters
	rows, err = Find(product, Query{Where: []Condition{{Column: "name", Value: `' OR 1=1 --`}}})
	assert.NoError(t, err)
	assert.Len(t, rows, 0)

	// column names and operators are checked against the schema
	_, err = Find(product, Query{Where: []Condition{{Column: `name" OR 1=1 --`, Value: "x"}}})
	assert.Error(t, err)
	_, err = Find(product, Query{Order: []Order{{Column: "name; DROP TABLE user"}}})
	assert.Error(t, err)
	_, err = Find(product, Query{Where: []Condition{{Column: "name", Op: "= 1 OR", Value: "x"}}})
	assert.Error(t, err)

	count, err := Count(product, nil)
	assert.NoError(t, err)
	assert.Equal(t, 3, count)
	rows, err = Find(product, Query{Limit: 2, Offset: 2})
	assert.NoError(t, err)
	assert.Len(t, rows, 1)

	assert.True(t, errors.Is(DeleteRow(category, catID), ErrReferenced))
	refs, err := ReferencedBy(category)
	assert.NoError(t, err)
	assert.Len(t, refs, 1)

	price := product.Column("price")
	assert.NoError(t, UpdateColumn(product, price, Column{Name: "cost", Label: "Cost", Unique: false}))
	product, _ = Get("product")
	assert.NotNil(t, product.Column("cost"))
	assert.Error(t, UpdateColumn(product, product.Column("active"), Column{Name: "name"}))
	assert.True(t, errors.Is(UpdateColumn(product, product.Column("category"), Column{Name: "category", Unique: true}), ErrNotUnique))
	assert.NoError(t, MoveColumn(product, product.Column("cost"), -1))
	product, _ = Get("product")
	assert.Equal(t, "cost", product.Columns[0].Name)
	assert.NoError(t, DeleteColumn(product, product.Column("category")))
	product, _ = Get("product")
	assert.Len(t, product.Columns, 3)
	assert.NoError(t, DeleteRow(category, catID))
	assert.NoError(t, Delete(product))
	_, err = Get("product")
	assert.True(t, errors.Is(err, ErrNotFound))
	exists, _ = Exists("product")
	assert.False(t, exists)
}
