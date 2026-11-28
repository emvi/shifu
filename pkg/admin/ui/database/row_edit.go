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

const maxReferenceOptions = 1000

type rowEditData struct {
	Lang       string
	Collection *collection.Collection
	ID         int64
	Fields     []rowField
	Query      string
	Errors     map[string]string
}

type rowField struct {
	Column  collection.Column
	Value   string
	Options []referenceOption
	Error   string
}

type referenceOption struct {
	Value string
	Label string
}

// EditRow renders the dialog to add or edit a row.
func EditRow(w http.ResponseWriter, r *http.Request) {
	c, ok := getCollection(w, r)

	if !ok {
		return
	}

	var row collection.Row
	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)

	if id != 0 {
		var err error
		row, err = collection.GetRow(c, id)

		if err != nil {
			if errors.Is(err, collection.ErrNotFound) {
				w.WriteHeader(http.StatusNotFound)
			} else {
				slog.Error("Error loading row", "error", err)
				w.WriteHeader(http.StatusInternalServerError)
			}

			return
		}
	}

	data := rowEditData{
		Lang:       tpl.GetUILanguage(r),
		Collection: c,
		ID:         id,
		Query:      stateQuery(r),
	}
	input := make(map[string]string)

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		for _, column := range c.Columns {
			input[column.Name] = r.PostForm.Get(column.Name)
		}

		_, errs, err := collection.SaveRow(c, id, input)

		if err != nil {
			slog.Error("Error saving row", "error", err)
			errs = map[string]string{"": "db_error_save"}
		}

		if len(errs) == 0 {
			renderContent(w, r, c)
			return
		}

		data.Errors = errs
	} else {
		for _, column := range c.Columns {
			if row != nil {
				input[column.Name] = formValue(&column, row[column.Name])
			} else {
				input[column.Name] = column.DefaultValue
			}
		}
	}

	fields, err := rowFields(c, input, data.Errors)

	if err != nil {
		slog.Error("Error loading row fields", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	data.Fields = fields

	if r.Method == http.MethodPost {
		w.WriteHeader(http.StatusBadRequest)
		tpl.Get().Execute(w, "database-row-edit-form.html", data)
		return
	}

	tpl.Get().Execute(w, "database-row-edit.html", struct {
		WindowOptions ui.WindowOptions
		rowEditData
	}{
		WindowOptions: ui.WindowOptions{
			ID:         "shifu-database-row-edit",
			TitleTpl:   "database-row-edit-window-title",
			ContentTpl: "database-row-edit-window-content",
			MinWidth:   400,
			MaxWidth:   800,
			Overlay:    true,
			Lang:       data.Lang,
		},
		rowEditData: data,
	})
}

// DeleteRow renders the dialog to delete a row.
func DeleteRow(w http.ResponseWriter, r *http.Request) {
	c, ok := getCollection(w, r)

	if !ok {
		return
	}

	id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	row, err := collection.GetRow(c, id)

	if err != nil {
		if errors.Is(err, collection.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
		} else {
			slog.Error("Error loading row", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
		}

		return
	}

	data := deleteData{
		Lang:       tpl.GetUILanguage(r),
		Collection: c,
		Action:     fmt.Sprintf("row/delete?collection=%s&id=%d&%s", c.Name, id, stateQuery(r)),
		Confirm:    "db_delete_row_confirm",
		Name:       rowLabel(c, row),
		Submit:     "db_delete_row_submit",
		WindowID:   "shifu-database-row-delete",
	}

	if r.Method == http.MethodDelete {
		if err := collection.DeleteRow(c, id); err != nil {
			if errors.Is(err, collection.ErrReferenced) {
				data.Error = collection.ErrReferenced.Error()
			} else {
				slog.Error("Error deleting row", "error", err)
				data.Error = "db_error_save"
			}

			w.WriteHeader(http.StatusBadRequest)
			tpl.Get().Execute(w, "database-delete-form.html", data)
			return
		}

		renderContent(w, r, c)
		return
	}

	renderDeleteWindow(w, data, "db_delete_row_window_title")
}

func rowFields(c *collection.Collection, input, errs map[string]string) ([]rowField, error) {
	fields := make([]rowField, 0, len(c.Columns))

	for _, column := range c.Columns {
		field := rowField{
			Column: column,
			Value:  input[column.Name],
			Error:  errs[column.Name],
		}

		if column.Type == collection.TypeReference {
			ref, err := collection.Get(column.Reference)

			if err != nil {
				return nil, err
			}

			rows, err := collection.Find(ref, collection.Query{Limit: maxReferenceOptions})

			if err != nil {
				return nil, err
			}

			for _, row := range rows {
				field.Options = append(field.Options, referenceOption{
					Value: strconv.FormatInt(row.ID(), 10),
					Label: rowLabel(ref, row),
				})
			}
		}

		fields = append(fields, field)
	}

	return fields, nil
}

// formValue converts a database value to the value of an HTML input.
func formValue(column *collection.Column, value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case bool:
		if v {
			return "on"
		}

		return ""
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case string:
		if column.Type == collection.TypeDateTime {
			return strings.Replace(v, " ", "T", 1)
		}

		return v
	default:
		return fmt.Sprint(v)
	}
}

func stateQuery(r *http.Request) string {
	query := r.URL.Query()
	return url.Values{"page": {query.Get("page")}, "order": {query.Get("order")}}.Encode()
}
