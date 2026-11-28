package cms

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/emvi/shifu/pkg/admin/collection"
)

const maxRows = 1000

// DBPage is a page of rows returned by the dbPage template function.
type DBPage struct {
	Rows    []collection.Row
	Page    int
	PerPage int
	Pages   int
	Total   int
	Prev    int
	Next    int
}

func dbFind(name string, options ...any) []collection.Row {
	c, query, ok := dbQuery("dbFind", name, options)

	if !ok {
		return nil
	}

	rows, err := collection.Find(c, query)

	if err != nil {
		slog.Error("Error finding rows in template", "function", "dbFind", "collection", name, "error", err)
		return nil
	}

	return rows
}

func dbFindOne(name string, options ...any) collection.Row {
	c, query, ok := dbQuery("dbFindOne", name, options)

	if !ok {
		return nil
	}

	query.Limit = 1
	rows, err := collection.Find(c, query)

	if err != nil {
		slog.Error("Error finding row in template", "function", "dbFindOne", "collection", name, "error", err)
		return nil
	}

	if len(rows) == 0 {
		return nil
	}

	return rows[0]
}

func dbGet(name string, id any) collection.Row {
	rowID, err := toInt64(id)

	if err != nil {
		return nil
	}

	return dbFindOne(name, "where", map[string]any{"id": rowID})
}

func dbCount(name string, options ...any) int {
	c, query, ok := dbQuery("dbCount", name, options)

	if !ok {
		return 0
	}

	count, err := collection.Count(c, query.Where)

	if err != nil {
		slog.Error("Error counting rows in template", "function", "dbCount", "collection", name, "error", err)
		return 0
	}

	return count
}

func dbPage(name string, page, perPage any, options ...any) *DBPage {
	result := &DBPage{Page: 1, PerPage: 10}

	if p, err := toInt64(page); err == nil && p > 0 {
		result.Page = int(p)
	}

	if p, err := toInt64(perPage); err == nil && p > 0 {
		result.PerPage = int(min(p, maxRows))
	}

	c, query, ok := dbQuery("dbPage", name, options)

	if !ok {
		return result
	}

	total, err := collection.Count(c, query.Where)

	if err != nil {
		slog.Error("Error counting rows in template", "function", "dbPage", "collection", name, "error", err)
		return result
	}

	result.Total = total
	result.Pages = max((total+result.PerPage-1)/result.PerPage, 1)
	query.Limit = result.PerPage
	query.Offset = (result.Page - 1) * result.PerPage
	rows, err := collection.Find(c, query)

	if err != nil {
		slog.Error("Error finding rows in template", "function", "dbPage", "collection", name, "error", err)
		return result
	}

	result.Rows = rows

	if result.Page > 1 {
		result.Prev = min(result.Page-1, result.Pages)
	}

	if result.Page < result.Pages {
		result.Next = result.Page + 1
	}

	return result
}

func dbQuery(function, name string, options []any) (*collection.Collection, collection.Query, bool) {
	query := collection.Query{Limit: maxRows}
	c, err := collection.Get(name)

	if err != nil {
		slog.Error("Error loading collection in template", "function", function, "collection", name, "error", err)
		return nil, query, false
	}

	if len(options)%2 != 0 {
		slog.Error("Invalid number of options in template function, expected key-value pairs", "function", function, "collection", name)
		return nil, query, false
	}

	for i := 0; i < len(options); i += 2 {
		key, _ := options[i].(string)
		value := options[i+1]

		switch key {
		case "where":
			where, ok := value.(map[string]any)

			if !ok {
				slog.Error("Option where must be a dict", "function", function, "collection", name)
				return nil, query, false
			}

			for k, v := range where {
				column, op, _ := strings.Cut(k, "__")
				query.Where = append(query.Where, collection.Condition{Column: column, Op: op, Value: v})
			}
		case "order":
			query.Order = collection.ParseOrder(fmt.Sprint(value))
		case "limit":
			limit, err := toInt64(value)

			if err != nil {
				slog.Error("Option limit must be a number", "function", function, "collection", name)
				return nil, query, false
			}

			query.Limit = int(min(max(limit, 1), maxRows))
		case "offset":
			offset, err := toInt64(value)

			if err != nil {
				slog.Error("Option offset must be a number", "function", function, "collection", name)
				return nil, query, false
			}

			query.Offset = int(max(offset, 0))
		default:
			slog.Error("Unknown option in template function", "function", function, "collection", name, "option", key)
			return nil, query, false
		}
	}

	return c, query, true
}

func toInt64(v any) (int64, error) {
	switch value := v.(type) {
	case int:
		return int64(value), nil
	case int64:
		return value, nil
	case int32:
		return int64(value), nil
	case uint64:
		return int64(value), nil
	case float64:
		return int64(value), nil
	case string:
		return strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	case nil:
		return 0, fmt.Errorf("value is nil")
	default:
		return strconv.ParseInt(fmt.Sprint(value), 10, 64)
	}
}
