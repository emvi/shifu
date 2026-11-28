package collection

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/emvi/shifu/pkg/admin/db"
	"github.com/jmoiron/sqlx"
)

const (
	// TablePrefix is the prefix for all collection tables.
	TablePrefix = "shifu_"

	// TypeText is a single line text.
	TypeText = "text"

	// TypeTextarea is a multi line text.
	TypeTextarea = "textarea"

	// TypeInteger is a whole number.
	TypeInteger = "integer"

	// TypeReal is a floating point number.
	TypeReal = "real"

	// TypeBoolean is a boolean value.
	TypeBoolean = "boolean"

	// TypeDate is a date (YYYY-MM-DD).
	TypeDate = "date"

	// TypeDateTime is a date and time (YYYY-MM-DD HH:MM:SS).
	TypeDateTime = "datetime"

	// TypeReference is a foreign key referencing the ID of a row in another collection.
	TypeReference = "reference"
)

var (
	// Types is the list of available column types.
	Types = []string{TypeText, TypeTextarea, TypeInteger, TypeReal, TypeBoolean, TypeDate, TypeDateTime, TypeReference}

	sqlTypes = map[string]string{
		TypeText:      "TEXT",
		TypeTextarea:  "TEXT",
		TypeInteger:   "INTEGER",
		TypeReal:      "REAL",
		TypeBoolean:   "INTEGER",
		TypeDate:      "TEXT",
		TypeDateTime:  "TEXT",
		TypeReference: "INTEGER",
	}

	namePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

	// ErrNotFound is returned if a collection, column, or row does not exist.
	ErrNotFound = errors.New("not found")

	// ErrNoDatabase is returned if the database is not connected (admin UI disabled).
	ErrNoDatabase = errors.New("the database is not connected")
)

// Collection is a user defined table.
type Collection struct {
	ID      int      `db:"id"`
	Name    string   `db:"name"`
	Label   string   `db:"label"`
	Columns []Column `db:"-"`
}

// Column is a column of a collection.
type Column struct {
	ID           int    `db:"id"`
	CollectionID int    `db:"collection_id"`
	Name         string `db:"name"`
	Label        string `db:"label"`
	Type         string `db:"type"`
	Required     bool   `db:"required"`
	Unique       bool   `db:"is_unique"`
	DefaultValue string `db:"default_value"`
	Reference    string `db:"reference"`
	Position     int    `db:"position"`
}

// DisplayLabel returns the label or the name if the label is empty.
func (c *Collection) DisplayLabel() string {
	if c.Label != "" {
		return c.Label
	}

	return c.Name
}

// Column returns the column for given name or nil.
func (c *Collection) Column(name string) *Column {
	for i := range c.Columns {
		if c.Columns[i].Name == name {
			return &c.Columns[i]
		}
	}

	return nil
}

// HasColumn returns true if the column exists. "id" is always available.
func (c *Collection) HasColumn(name string) bool {
	return name == "id" || c.Column(name) != nil
}

// DisplayColumn returns the first text column used to describe a row, or nil.
func (c *Collection) DisplayColumn() *Column {
	for i := range c.Columns {
		if c.Columns[i].Type == TypeText {
			return &c.Columns[i]
		}
	}

	return nil
}

func (c *Collection) table() string {
	return quote(TablePrefix + c.Name)
}

// DisplayLabel returns the label or the name if the label is empty.
func (c *Column) DisplayLabel() string {
	if c.Label != "" {
		return c.Label
	}

	return c.Name
}

// ValidName returns true if the name can be used for a collection or column.
func ValidName(name string) bool {
	return namePattern.MatchString(name) && name != "id"
}

// ValidType returns true if the column type exists.
func ValidType(t string) bool {
	_, ok := sqlTypes[t]
	return ok
}

// quote quotes an identifier. Identifiers must be validated using ValidName before.
func quote(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func uniqueIndexName(collection, column string) string {
	return quote(fmt.Sprintf("%s%s_%s_unique", TablePrefix, collection, column))
}

func conn() (*sqlx.DB, error) {
	if db.Get() == nil {
		return nil, ErrNoDatabase
	}

	return db.Get(), nil
}

// List returns all collections without columns ordered by name.
func List() ([]Collection, error) {
	c, err := conn()

	if err != nil {
		return nil, err
	}

	var collections []Collection

	if err := c.Select(&collections, `SELECT * FROM "collection" ORDER BY name`); err != nil {
		return nil, err
	}

	return collections, nil
}

// Get returns the collection for given name including its columns.
func Get(name string) (*Collection, error) {
	c, err := conn()

	if err != nil {
		return nil, err
	}

	collection := new(Collection)

	if err := c.Get(collection, `SELECT * FROM "collection" WHERE name = ?`, name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}

		return nil, err
	}

	if err := c.Select(&collection.Columns, `SELECT * FROM "collection_column" WHERE collection_id = ? ORDER BY position, id`, collection.ID); err != nil {
		return nil, err
	}

	return collection, nil
}

// Exists returns true if a collection with given name exists.
func Exists(name string) (bool, error) {
	c, err := conn()

	if err != nil {
		return false, err
	}

	var exists bool

	if err := c.Get(&exists, `SELECT EXISTS (SELECT 1 FROM "collection" WHERE name = ?) OR EXISTS (SELECT 1 FROM sqlite_master WHERE name = ?)`, name, TablePrefix+name); err != nil {
		return false, err
	}

	return exists, nil
}

// Create creates a new collection with an auto incrementing "id" primary key.
func Create(name, label string) error {
	if !ValidName(name) {
		return errors.New("invalid collection name")
	}

	return tx(func(tx *sqlx.Tx) error {
		if _, err := tx.Exec(`INSERT INTO "collection" (name, label) VALUES (?, ?)`, name, label); err != nil {
			return err
		}

		_, err := tx.Exec(fmt.Sprintf(`CREATE TABLE %s (id INTEGER PRIMARY KEY AUTOINCREMENT)`, quote(TablePrefix+name)))
		return err
	})
}

// UpdateLabel updates the label of a collection.
func UpdateLabel(collection *Collection, label string) error {
	c, err := conn()

	if err != nil {
		return err
	}

	_, err = c.Exec(`UPDATE "collection" SET label = ? WHERE id = ?`, label, collection.ID)
	return err
}

// ReferencedBy returns the columns of other collections referencing given collection.
func ReferencedBy(collection *Collection) ([]Column, error) {
	c, err := conn()

	if err != nil {
		return nil, err
	}

	var columns []Column

	if err := c.Select(&columns, `SELECT * FROM "collection_column" WHERE type = ? AND reference = ? AND collection_id != ?`, TypeReference, collection.Name, collection.ID); err != nil {
		return nil, err
	}

	return columns, nil
}

// Delete drops a collection and all of its data.
func Delete(collection *Collection) error {
	return tx(func(tx *sqlx.Tx) error {
		if _, err := tx.Exec(fmt.Sprintf(`DROP TABLE IF EXISTS %s`, collection.table())); err != nil {
			return err
		}

		if _, err := tx.Exec(`DELETE FROM "collection_column" WHERE collection_id = ?`, collection.ID); err != nil {
			return err
		}

		_, err := tx.Exec(`DELETE FROM "collection" WHERE id = ?`, collection.ID)
		return err
	})
}

// AddColumn adds a column to the collection.
func AddColumn(collection *Collection, column Column) error {
	if err := validateColumn(collection, &column, nil); err != nil {
		return err
	}

	return tx(func(tx *sqlx.Tx) error {
		if _, err := tx.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, collection.table(), quote(column.Name), sqlTypes[column.Type])); err != nil {
			return err
		}

		if column.DefaultValue != "" {
			value, err := convertValue(&column, column.DefaultValue)

			if err != nil {
				return err
			}

			if _, err := tx.Exec(fmt.Sprintf(`UPDATE %s SET %s = ? WHERE %s IS NULL`, collection.table(), quote(column.Name), quote(column.Name)), value); err != nil {
				return err
			}
		}

		if column.Unique {
			if _, err := tx.Exec(fmt.Sprintf(`CREATE UNIQUE INDEX %s ON %s (%s)`, uniqueIndexName(collection.Name, column.Name), collection.table(), quote(column.Name))); err != nil {
				return err
			}
		}

		_, err := tx.Exec(`INSERT INTO "collection_column" (collection_id, name, label, type, required, is_unique, default_value, reference, position)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, (SELECT coalesce(max(position), 0)+1 FROM "collection_column" WHERE collection_id = ?))`,
			collection.ID, column.Name, column.Label, column.Type, column.Required, column.Unique, column.DefaultValue, column.Reference, collection.ID)
		return err
	})
}

// UpdateColumn updates a column. The type and reference cannot be changed.
func UpdateColumn(collection *Collection, existing *Column, column Column) error {
	column.Type = existing.Type
	column.Reference = existing.Reference

	if err := validateColumn(collection, &column, existing); err != nil {
		return err
	}

	return tx(func(tx *sqlx.Tx) error {
		if existing.Unique {
			if _, err := tx.Exec(fmt.Sprintf(`DROP INDEX IF EXISTS %s`, uniqueIndexName(collection.Name, existing.Name))); err != nil {
				return err
			}
		}

		if existing.Name != column.Name {
			if _, err := tx.Exec(fmt.Sprintf(`ALTER TABLE %s RENAME COLUMN %s TO %s`, collection.table(), quote(existing.Name), quote(column.Name))); err != nil {
				return err
			}
		}

		if column.Unique {
			if _, err := tx.Exec(fmt.Sprintf(`CREATE UNIQUE INDEX %s ON %s (%s)`, uniqueIndexName(collection.Name, column.Name), collection.table(), quote(column.Name))); err != nil {
				return ErrNotUnique
			}
		}

		_, err := tx.Exec(`UPDATE "collection_column" SET name = ?, label = ?, required = ?, is_unique = ?, default_value = ? WHERE id = ?`,
			column.Name, column.Label, column.Required, column.Unique, column.DefaultValue, existing.ID)
		return err
	})
}

// MoveColumn moves a column up (direction < 0) or down (direction > 0).
func MoveColumn(collection *Collection, column *Column, direction int) error {
	index := -1

	for i := range collection.Columns {
		if collection.Columns[i].ID == column.ID {
			index = i
			break
		}
	}

	target := index + direction

	if index < 0 || direction == 0 || target < 0 || target >= len(collection.Columns) {
		return nil
	}

	columns := make([]Column, len(collection.Columns))
	copy(columns, collection.Columns)
	columns[index], columns[target] = columns[target], columns[index]
	return tx(func(tx *sqlx.Tx) error {
		for i, c := range columns {
			if _, err := tx.Exec(`UPDATE "collection_column" SET position = ? WHERE id = ?`, i+1, c.ID); err != nil {
				return err
			}
		}

		return nil
	})
}

// DeleteColumn removes a column and its data from the collection.
func DeleteColumn(collection *Collection, column *Column) error {
	return tx(func(tx *sqlx.Tx) error {
		if _, err := tx.Exec(fmt.Sprintf(`DROP INDEX IF EXISTS %s`, uniqueIndexName(collection.Name, column.Name))); err != nil {
			return err
		}

		if _, err := tx.Exec(fmt.Sprintf(`ALTER TABLE %s DROP COLUMN %s`, collection.table(), quote(column.Name))); err != nil {
			return err
		}

		_, err := tx.Exec(`DELETE FROM "collection_column" WHERE id = ?`, column.ID)
		return err
	})
}

// ColumnError is a validation error for a form field.
type ColumnError struct {
	Field string
	Err   string
}

func (e *ColumnError) Error() string {
	return e.Err
}

func validateColumn(collection *Collection, column *Column, existing *Column) error {
	column.Name = strings.TrimSpace(column.Name)
	column.Label = strings.TrimSpace(column.Label)

	if column.Name == "" {
		return &ColumnError{"name", "db_error_name_required"}
	}

	if !ValidName(column.Name) {
		return &ColumnError{"name", "db_error_name_invalid"}
	}

	if other := collection.Column(column.Name); other != nil && (existing == nil || other.ID != existing.ID) {
		return &ColumnError{"name", "db_error_column_exists"}
	}

	if !ValidType(column.Type) {
		return &ColumnError{"type", "db_error_type_invalid"}
	}

	if column.Type == TypeReference {
		if column.Reference == "" {
			return &ColumnError{"reference", "db_error_reference_required"}
		}

		ref, err := Get(column.Reference)

		if err != nil || ref == nil {
			return &ColumnError{"reference", "db_error_reference_invalid"}
		}
	} else {
		column.Reference = ""
	}

	if column.Type == TypeBoolean {
		column.Unique = false
		column.Required = false
	}

	if column.DefaultValue != "" {
		if _, err := convertValue(column, column.DefaultValue); err != nil {
			return &ColumnError{"default_value", "db_error_default_invalid"}
		}

		if column.Type == TypeReference {
			id, _ := convertValue(column, column.DefaultValue)
			ref, _ := Get(column.Reference)

			if exists, err := rowExists(ref, id.(int64)); err != nil || !exists {
				return &ColumnError{"default_value", "db_error_default_invalid"}
			}
		}
	}

	return nil
}

func tx(fn func(*sqlx.Tx) error) error {
	c, err := conn()

	if err != nil {
		return err
	}

	t, err := c.Beginx()

	if err != nil {
		return err
	}

	if err := fn(t); err != nil {
		if rbErr := t.Rollback(); rbErr != nil {
			return errors.Join(err, rbErr)
		}

		return err
	}

	return t.Commit()
}
