package collection

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// DateFormat is the format dates are stored in.
	DateFormat = "2006-01-02"

	// DateTimeFormat is the format date times are stored in.
	DateTimeFormat = "2006-01-02 15:04:05"
)

var (
	// ErrNotUnique is returned if a unique constraint is violated.
	ErrNotUnique = errors.New("db_error_not_unique")

	// ErrReferenced is returned if a row or collection is still referenced.
	ErrReferenced = errors.New("db_error_referenced")

	dateTimeInputFormats = []string{DateTimeFormat, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04", time.RFC3339}
)

// Row is a row of a collection. The keys are the column names including "id".
type Row map[string]any

// ID returns the ID of the row.
func (r Row) ID() int64 {
	id, _ := r["id"].(int64)
	return id
}

// GetRow returns the row for given ID.
func GetRow(collection *Collection, id int64) (Row, error) {
	rows, err := Find(collection, Query{Where: []Condition{{Column: "id", Op: "eq", Value: id}}, Limit: 1})

	if err != nil {
		return nil, err
	}

	if len(rows) == 0 {
		return nil, ErrNotFound
	}

	return rows[0], nil
}

// SaveRow validates and inserts (id = 0) or updates a row.
// The input values are form values by column name. Validation errors are returned by column name.
func SaveRow(collection *Collection, id int64, input map[string]string) (int64, map[string]string, error) {
	c, err := conn()

	if err != nil {
		return 0, nil, err
	}

	errs := make(map[string]string)
	columns := make([]string, 0, len(collection.Columns))
	placeholders := make([]string, 0, len(collection.Columns))
	values := make([]any, 0, len(collection.Columns)+1)

	for i := range collection.Columns {
		column := &collection.Columns[i]
		raw := strings.TrimSpace(input[column.Name])

		if column.Type == TypeTextarea {
			raw = input[column.Name]
		}

		value, err := convertValue(column, raw)

		if err != nil {
			errs[column.Name] = "db_error_value_invalid"
			continue
		}

		if value == nil && column.Required {
			errs[column.Name] = "db_error_value_required"
			continue
		}

		if value != nil && column.Type == TypeReference {
			ref, err := Get(column.Reference)

			if err != nil {
				return 0, nil, err
			}

			if exists, err := rowExists(ref, value.(int64)); err != nil {
				return 0, nil, err
			} else if !exists {
				errs[column.Name] = "db_error_reference_row_invalid"
				continue
			}
		}

		if value != nil && column.Unique {
			var exists bool

			if err := c.Get(&exists, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s WHERE %s = ? AND id != ?)`, collection.table(), quote(column.Name)), value, id); err != nil {
				return 0, nil, err
			}

			if exists {
				errs[column.Name] = ErrNotUnique.Error()
				continue
			}
		}

		columns = append(columns, quote(column.Name))
		placeholders = append(placeholders, "?")
		values = append(values, value)
	}

	if len(errs) > 0 {
		return 0, errs, nil
	}

	if id == 0 {
		var query string

		if len(columns) == 0 {
			query = fmt.Sprintf(`INSERT INTO %s DEFAULT VALUES`, collection.table())
		} else {
			query = fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`, collection.table(), strings.Join(columns, ", "), strings.Join(placeholders, ", "))
		}

		result, err := c.Exec(query, values...)

		if err != nil {
			return 0, nil, err
		}

		id, err = result.LastInsertId()
		return id, nil, err
	}

	if len(columns) > 0 {
		set := make([]string, len(columns))

		for i := range columns {
			set[i] = columns[i] + " = ?"
		}

		values = append(values, id)

		if _, err := c.Exec(fmt.Sprintf(`UPDATE %s SET %s WHERE id = ?`, collection.table(), strings.Join(set, ", ")), values...); err != nil {
			return 0, nil, err
		}
	}

	return id, nil, nil
}

// DeleteRow deletes a row. Returns ErrReferenced if the row is referenced by a row in another collection.
func DeleteRow(collection *Collection, id int64) error {
	c, err := conn()

	if err != nil {
		return err
	}

	var references []Column

	if err := c.Select(&references, `SELECT * FROM "collection_column" WHERE type = ? AND reference = ?`, TypeReference, collection.Name); err != nil {
		return err
	}

	for _, ref := range references {
		var name string

		if err := c.Get(&name, `SELECT name FROM "collection" WHERE id = ?`, ref.CollectionID); err != nil {
			return err
		}

		var exists bool

		if err := c.Get(&exists, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s WHERE %s = ?)`, quote(TablePrefix+name), quote(ref.Name)), id); err != nil {
			return err
		}

		if exists {
			return ErrReferenced
		}
	}

	_, err = c.Exec(fmt.Sprintf(`DELETE FROM %s WHERE id = ?`, collection.table()), id)
	return err
}

func rowExists(collection *Collection, id int64) (bool, error) {
	c, err := conn()

	if err != nil {
		return false, err
	}

	var exists bool

	if err := c.Get(&exists, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s WHERE id = ?)`, collection.table()), id); err != nil {
		return false, err
	}

	return exists, nil
}

// convertValue converts a form value to the database value for the column type.
// An empty value is converted to nil (NULL), except for booleans.
func convertValue(column *Column, value string) (any, error) {
	if column.Type == TypeBoolean {
		switch strings.ToLower(value) {
		case "on", "true", "1", "yes":
			return int64(1), nil
		case "", "off", "false", "0", "no":
			return int64(0), nil
		default:
			return nil, errors.New("invalid boolean")
		}
	}

	if value == "" {
		return nil, nil
	}

	switch column.Type {
	case TypeInteger, TypeReference:
		return strconv.ParseInt(value, 10, 64)
	case TypeReal:
		return strconv.ParseFloat(strings.Replace(value, ",", ".", 1), 64)
	case TypeDate:
		d, err := time.Parse(DateFormat, value)

		if err != nil {
			return nil, err
		}

		return d.Format(DateFormat), nil
	case TypeDateTime:
		for _, format := range dateTimeInputFormats {
			if d, err := time.Parse(format, value); err == nil {
				return d.Format(DateTimeFormat), nil
			}
		}

		return nil, errors.New("invalid date time")
	default:
		return value, nil
	}
}

// fromDatabase converts a value read from SQLite to the Go type for the column.
func fromDatabase(column *Column, value any) any {
	if b, ok := value.([]byte); ok {
		value = string(b)
	}

	if value == nil || column == nil {
		return value
	}

	switch column.Type {
	case TypeBoolean:
		switch v := value.(type) {
		case int64:
			return v != 0
		case string:
			return v == "1" || v == "true"
		}
	case TypeInteger, TypeReference:
		if v, ok := value.(string); ok {
			if i, err := strconv.ParseInt(v, 10, 64); err == nil {
				return i
			}
		}
	case TypeReal:
		switch v := value.(type) {
		case int64:
			return float64(v)
		case string:
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				return f
			}
		}
	default:
		if v, ok := value.(string); ok {
			return v
		}

		return fmt.Sprint(value)
	}

	return value
}
