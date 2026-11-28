package database

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/emvi/shifu/pkg/admin/collection"
	"github.com/emvi/shifu/pkg/admin/tpl"
	"github.com/emvi/shifu/pkg/admin/ui"
)

const (
	rowsPerPage = 25
	viewRows    = "rows"
	viewColumns = "columns"
)

// ContentData is the data for the collection list and content panel.
type ContentData struct {
	Lang        string
	Collections []collection.Collection
	Collection  *collection.Collection
	View        string
	Rows        []RowView
	Page        int
	Pages       int
	Total       int
	Order       string
	Query       string
	OOB         bool
}

// RowView is a formatted row.
type RowView struct {
	ID    int64
	Cells []string
}

// Database renders the database management dialog.
func Database(w http.ResponseWriter, r *http.Request) {
	lang := tpl.GetUILanguage(r)
	var c *collection.Collection

	if name := r.URL.Query().Get("collection"); name != "" {
		c, _ = collection.Get(name)
	}

	content, err := loadContent(r, c, false)

	if err != nil {
		slog.Error("Error loading collection content", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	tpl.Get().Execute(w, "database.html", struct {
		WindowOptions ui.WindowOptions
		ContentData
	}{
		WindowOptions: ui.WindowOptions{
			ID:         "shifu-database",
			TitleTpl:   "database-window-title",
			ContentTpl: "database-window-content",
			MinWidth:   800,
			Resizable:  true,
			Lang:       lang,
		},
		ContentData: content,
	})
}

// Content renders the content panel for a collection (rows or columns).
func Content(w http.ResponseWriter, r *http.Request) {
	c, ok := getCollection(w, r)

	if !ok {
		return
	}

	renderContent(w, r, c)
}

func getCollection(w http.ResponseWriter, r *http.Request) (*collection.Collection, bool) {
	c, err := collection.Get(r.URL.Query().Get("collection"))

	if err != nil {
		if errors.Is(err, collection.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
		} else {
			slog.Error("Error loading collection", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
		}

		return nil, false
	}

	return c, true
}

func renderContent(w http.ResponseWriter, r *http.Request, c *collection.Collection) {
	content, err := loadContent(r, c, true)

	if err != nil {
		slog.Error("Error loading collection content", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	tpl.Get().Execute(w, "database-content.html", content)
}

func loadContent(r *http.Request, c *collection.Collection, oob bool) (ContentData, error) {
	collections, err := collection.List()

	if err != nil {
		return ContentData{}, err
	}

	query := r.URL.Query()
	content := ContentData{
		Lang:        tpl.GetUILanguage(r),
		Collections: collections,
		Collection:  c,
		View:        viewRows,
		Page:        1,
		Pages:       1,
		OOB:         oob,
	}

	if c == nil {
		return content, nil
	}

	if query.Get("view") == viewColumns {
		content.View = viewColumns
	}

	if page, err := strconv.Atoi(query.Get("page")); err == nil && page > 0 {
		content.Page = page
	}

	order := collection.ParseOrder(query.Get("order"))

	if len(order) == 1 && c.HasColumn(order[0].Column) {
		content.Order = query.Get("order")
	} else {
		order = nil
	}

	content.Query = url.Values{"page": {strconv.Itoa(content.Page)}, "order": {content.Order}}.Encode()

	if content.View == viewColumns {
		return content, nil
	}

	total, err := collection.Count(c, nil)

	if err != nil {
		return content, err
	}

	content.Total = total
	content.Pages = max((total+rowsPerPage-1)/rowsPerPage, 1)
	content.Page = min(content.Page, content.Pages)
	rows, err := collection.Find(c, collection.Query{
		Order:  order,
		Limit:  rowsPerPage,
		Offset: (content.Page - 1) * rowsPerPage,
	})

	if err != nil {
		return content, err
	}

	content.Rows, err = formatRows(c, rows)
	return content, err
}

func formatRows(c *collection.Collection, rows []collection.Row) ([]RowView, error) {
	labels := make(map[string]map[int64]string)

	for _, column := range c.Columns {
		if column.Type != collection.TypeReference {
			continue
		}

		ids := make([]int64, 0, len(rows))

		for _, row := range rows {
			if id, ok := row[column.Name].(int64); ok {
				ids = append(ids, id)
			}
		}

		var err error
		labels[column.Name], err = referenceLabels(column.Reference, ids)

		if err != nil {
			return nil, err
		}
	}

	result := make([]RowView, 0, len(rows))

	for _, row := range rows {
		view := RowView{ID: row.ID(), Cells: make([]string, 0, len(c.Columns))}

		for _, column := range c.Columns {
			value := row[column.Name]
			cell := ""

			switch v := value.(type) {
			case nil:
			case bool:
				if v {
					cell = "✓"
				}
			case int64:
				cell = strconv.FormatInt(v, 10)

				if column.Type == collection.TypeReference {
					if label := labels[column.Name][v]; label != "" {
						cell = label
					}
				}
			case float64:
				cell = strconv.FormatFloat(v, 'f', -1, 64)
			default:
				cell = fmt.Sprint(v)
			}

			if len([]rune(cell)) > 80 {
				cell = string([]rune(cell)[:80]) + "…"
			}

			view.Cells = append(view.Cells, cell)
		}

		result = append(result, view)
	}

	return result, nil
}

// referenceLabels returns the display labels ("#id label") for rows of a referenced collection.
func referenceLabels(name string, ids []int64) (map[int64]string, error) {
	labels := make(map[int64]string)

	if len(ids) == 0 {
		return labels, nil
	}

	ref, err := collection.Get(name)

	if err != nil {
		return nil, err
	}

	rows, err := collection.Find(ref, collection.Query{Where: []collection.Condition{{Column: "id", Op: "in", Value: ids}}})

	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		labels[row.ID()] = rowLabel(ref, row)
	}

	return labels, nil
}

func rowLabel(c *collection.Collection, row collection.Row) string {
	label := fmt.Sprintf("#%d", row.ID())

	if column := c.DisplayColumn(); column != nil {
		if v, ok := row[column.Name].(string); ok && strings.TrimSpace(v) != "" {
			label += " " + v
		}
	}

	return label
}
