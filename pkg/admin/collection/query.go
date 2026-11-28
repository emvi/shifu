package collection

import (
	"fmt"
	"html/template"
	"reflect"
	"strings"
	"time"
)

var operators = map[string]string{
	"eq":   "=",
	"ne":   "!=",
	"gt":   ">",
	"gte":  ">=",
	"lt":   "<",
	"lte":  "<=",
	"like": "LIKE",
}

// Condition filters rows by column.
// Op is one of eq, ne, gt, gte, lt, lte, like, in, null.
// For "in", the value must be a slice. For "null", a true value checks for NULL and false for NOT NULL.
type Condition struct {
	Column string
	Op     string
	Value  any
}

// Order sorts rows by column.
type Order struct {
	Column string
	Desc   bool
}

// Query selects rows from a collection.
type Query struct {
	Where  []Condition
	Order  []Order
	Limit  int
	Offset int
}

// Find returns all rows matching the query.
func Find(collection *Collection, query Query) ([]Row, error) {
	c, err := conn()

	if err != nil {
		return nil, err
	}

	where, args, err := buildWhere(collection, query.Where)

	if err != nil {
		return nil, err
	}

	order, err := buildOrder(collection, query.Order)

	if err != nil {
		return nil, err
	}

	columns := make([]string, 0, len(collection.Columns)+1)
	columns = append(columns, "id")

	for _, column := range collection.Columns {
		columns = append(columns, quote(column.Name))
	}

	var sql strings.Builder
	sql.WriteString(fmt.Sprintf(`SELECT %s FROM %s%s%s`, strings.Join(columns, ", "), collection.table(), where, order))

	if query.Limit > 0 || query.Offset > 0 {
		limit := query.Limit

		if limit <= 0 {
			limit = -1
		}

		sql.WriteString(" LIMIT ? OFFSET ?")
		args = append(args, limit, max(query.Offset, 0))
	}

	result, err := c.Queryx(sql.String(), args...)

	if err != nil {
		return nil, err
	}

	defer result.Close()
	rows := make([]Row, 0)

	for result.Next() {
		row := make(map[string]any)

		if err := result.MapScan(row); err != nil {
			return nil, err
		}

		for key, value := range row {
			if key == "id" {
				row[key] = fromDatabase(&Column{Type: TypeInteger}, value)
			} else {
				row[key] = fromDatabase(collection.Column(key), value)
			}
		}

		rows = append(rows, row)
	}

	return rows, result.Err()
}

// Count returns the number of rows matching the conditions.
func Count(collection *Collection, conditions []Condition) (int, error) {
	c, err := conn()

	if err != nil {
		return 0, err
	}

	where, args, err := buildWhere(collection, conditions)

	if err != nil {
		return 0, err
	}

	var count int

	if err := c.Get(&count, fmt.Sprintf(`SELECT count(*) FROM %s%s`, collection.table(), where), args...); err != nil {
		return 0, err
	}

	return count, nil
}

func buildWhere(collection *Collection, conditions []Condition) (string, []any, error) {
	if len(conditions) == 0 {
		return "", nil, nil
	}

	parts := make([]string, 0, len(conditions))
	args := make([]any, 0, len(conditions))

	for _, condition := range conditions {
		if !collection.HasColumn(condition.Column) {
			return "", nil, fmt.Errorf("column %q not found in collection %q", condition.Column, collection.Name)
		}

		column := quote(condition.Column)
		op := condition.Op

		if op == "" {
			op = "eq"
		}

		switch op {
		case "in":
			values := toSlice(condition.Value)

			if len(values) == 0 {
				parts = append(parts, "0 = 1")
				continue
			}

			placeholders := make([]string, len(values))

			for i, v := range values {
				placeholders[i] = "?"
				args = append(args, normalizeValue(v))
			}

			parts = append(parts, fmt.Sprintf("%s IN (%s)", column, strings.Join(placeholders, ", ")))
		case "null":
			if isTrue(condition.Value) {
				parts = append(parts, column+" IS NULL")
			} else {
				parts = append(parts, column+" IS NOT NULL")
			}
		default:
			sqlOp, ok := operators[op]

			if !ok {
				return "", nil, fmt.Errorf("operator %q not supported", op)
			}

			if condition.Value == nil {
				if op == "ne" {
					parts = append(parts, column+" IS NOT NULL")
				} else {
					parts = append(parts, column+" IS NULL")
				}

				continue
			}

			parts = append(parts, fmt.Sprintf("%s %s ?", column, sqlOp))
			args = append(args, normalizeValue(condition.Value))
		}
	}

	return " WHERE " + strings.Join(parts, " AND "), args, nil
}

func buildOrder(collection *Collection, order []Order) (string, error) {
	if len(order) == 0 {
		return " ORDER BY id", nil
	}

	parts := make([]string, 0, len(order))

	for _, o := range order {
		if !collection.HasColumn(o.Column) {
			return "", fmt.Errorf("column %q not found in collection %q", o.Column, collection.Name)
		}

		if o.Desc {
			parts = append(parts, quote(o.Column)+" DESC")
		} else {
			parts = append(parts, quote(o.Column)+" ASC")
		}
	}

	return " ORDER BY " + strings.Join(parts, ", "), nil
}

// ParseOrder parses an order string like "name" or "-price, name" (a leading "-" sorts descending).
func ParseOrder(order string) []Order {
	var result []Order

	for part := range strings.SplitSeq(order, ",") {
		part = strings.TrimSpace(part)
		desc := false

		if strings.HasPrefix(part, "-") {
			desc = true
			part = strings.TrimSpace(part[1:])
		} else if fields := strings.Fields(part); len(fields) == 2 {
			part = fields[0]
			desc = strings.EqualFold(fields[1], "desc")
		}

		if part != "" {
			result = append(result, Order{Column: part, Desc: desc})
		}
	}

	return result
}

func toSlice(v any) []any {
	if v == nil {
		return nil
	}

	value := reflect.ValueOf(v)

	if value.Kind() != reflect.Slice && value.Kind() != reflect.Array {
		return []any{v}
	}

	out := make([]any, value.Len())

	for i := range value.Len() {
		out[i] = value.Index(i).Interface()
	}

	return out
}

func isTrue(v any) bool {
	switch b := v.(type) {
	case bool:
		return b
	case string:
		return b == "true" || b == "1" || b == "on"
	default:
		return v != nil
	}
}

// normalizeValue converts template values to types supported by the SQLite driver.
func normalizeValue(v any) any {
	switch value := v.(type) {
	case nil, string, bool, int64, float64, []byte:
		return value
	case int:
		return int64(value)
	case int8:
		return int64(value)
	case int16:
		return int64(value)
	case int32:
		return int64(value)
	case uint:
		return int64(value)
	case uint8:
		return int64(value)
	case uint16:
		return int64(value)
	case uint32:
		return int64(value)
	case uint64:
		return int64(value)
	case float32:
		return float64(value)
	case time.Time:
		return value.Format(DateTimeFormat)
	case template.HTML:
		return string(value)
	case fmt.Stringer:
		return value.String()
	default:
		return fmt.Sprint(value)
	}
}
