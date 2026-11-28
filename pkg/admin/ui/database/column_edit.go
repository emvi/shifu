package database

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/emvi/shifu/pkg/admin/collection"
	"github.com/emvi/shifu/pkg/admin/tpl"
	"github.com/emvi/shifu/pkg/admin/ui"
)

type columnEditData struct {
	Lang        string
	Collection  *collection.Collection
	Existing    *collection.Column
	Column      collection.Column
	Types       []string
	Collections []collection.Collection
	Errors      map[string]string
}

// EditColumn renders the dialog to add or edit a column.
func EditColumn(w http.ResponseWriter, r *http.Request) {
	c, ok := getCollection(w, r)

	if !ok {
		return
	}

	var existing *collection.Column

	if name := r.URL.Query().Get("column"); name != "" {
		existing = c.Column(name)

		if existing == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
	}

	collections, err := collection.List()

	if err != nil {
		slog.Error("Error listing collections", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	data := columnEditData{
		Lang:        tpl.GetUILanguage(r),
		Collection:  c,
		Existing:    existing,
		Types:       collection.Types,
		Collections: collections,
		Errors:      make(map[string]string),
	}

	if r.Method == http.MethodPost {
		data.Column = collection.Column{
			Name:         strings.TrimSpace(r.FormValue("name")),
			Label:        strings.TrimSpace(r.FormValue("label")),
			Type:         r.FormValue("type"),
			Required:     r.FormValue("required") != "",
			Unique:       r.FormValue("unique") != "",
			DefaultValue: strings.TrimSpace(r.FormValue("default_value")),
			Reference:    r.FormValue("reference"),
		}

		if existing == nil {
			err = collection.AddColumn(c, data.Column)
		} else {
			err = collection.UpdateColumn(c, existing, data.Column)
		}

		if err != nil {
			var columnErr *collection.ColumnError

			if errors.As(err, &columnErr) {
				data.Errors[columnErr.Field] = columnErr.Err
			} else if errors.Is(err, collection.ErrNotUnique) {
				data.Errors["unique"] = collection.ErrNotUnique.Error()
			} else {
				slog.Error("Error saving column", "error", err)
				data.Errors["name"] = "db_error_save"
			}

			if existing != nil {
				data.Column.Type = existing.Type
				data.Column.Reference = existing.Reference
			}

			w.WriteHeader(http.StatusBadRequest)
			tpl.Get().Execute(w, "database-column-edit-form.html", data)
			return
		}

		c, err = collection.Get(c.Name)

		if err != nil {
			slog.Error("Error loading collection", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		renderContent(w, r, c)
		return
	}

	if existing != nil {
		data.Column = *existing
	} else {
		data.Column.Type = collection.TypeText
	}

	tpl.Get().Execute(w, "database-column-edit.html", struct {
		WindowOptions ui.WindowOptions
		columnEditData
	}{
		WindowOptions: ui.WindowOptions{
			ID:         "shifu-database-column-edit",
			TitleTpl:   "database-column-edit-window-title",
			ContentTpl: "database-column-edit-window-content",
			MinWidth:   400,
			Overlay:    true,
			Lang:       data.Lang,
		},
		columnEditData: data,
	})
}

// MoveColumn moves a column up or down.
func MoveColumn(w http.ResponseWriter, r *http.Request) {
	c, ok := getCollection(w, r)

	if !ok {
		return
	}

	column := c.Column(r.URL.Query().Get("column"))

	if column == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	direction, _ := strconv.Atoi(r.URL.Query().Get("direction"))

	if err := collection.MoveColumn(c, column, direction); err != nil {
		slog.Error("Error moving column", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	c, err := collection.Get(c.Name)

	if err != nil {
		slog.Error("Error loading collection", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	renderContent(w, r, c)
}

// DeleteColumn renders the dialog to delete a column.
func DeleteColumn(w http.ResponseWriter, r *http.Request) {
	c, ok := getCollection(w, r)

	if !ok {
		return
	}

	column := c.Column(r.URL.Query().Get("column"))

	if column == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	data := deleteData{
		Lang:       tpl.GetUILanguage(r),
		Collection: c,
		Action:     fmt.Sprintf("column/delete?collection=%s&column=%s&view=columns", c.Name, column.Name),
		Confirm:    "db_delete_column_confirm",
		Name:       column.DisplayLabel(),
		Submit:     "db_delete_column_submit",
		WindowID:   "shifu-database-column-delete",
	}

	if r.Method == http.MethodDelete {
		if err := collection.DeleteColumn(c, column); err != nil {
			slog.Error("Error deleting column", "error", err)
			data.Error = "db_error_save"
			w.WriteHeader(http.StatusBadRequest)
			tpl.Get().Execute(w, "database-delete-form.html", data)
			return
		}

		c, err := collection.Get(c.Name)

		if err != nil {
			slog.Error("Error loading collection", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		renderContent(w, r, c)
		return
	}

	renderDeleteWindow(w, data, "db_delete_column_window_title")
}
