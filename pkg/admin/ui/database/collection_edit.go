package database

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/emvi/shifu/pkg/admin/collection"
	"github.com/emvi/shifu/pkg/admin/tpl"
	"github.com/emvi/shifu/pkg/admin/ui"
)

type collectionEditData struct {
	Lang       string
	Collection *collection.Collection
	Name       string
	Label      string
	Errors     map[string]string
}

// EditCollection renders the dialog to create or edit a collection.
func EditCollection(w http.ResponseWriter, r *http.Request) {
	var c *collection.Collection

	if r.URL.Query().Get("collection") != "" {
		var ok bool
		c, ok = getCollection(w, r)

		if !ok {
			return
		}
	}

	data := collectionEditData{
		Lang:       tpl.GetUILanguage(r),
		Collection: c,
		Name:       strings.TrimSpace(r.FormValue("name")),
		Label:      strings.TrimSpace(r.FormValue("label")),
		Errors:     make(map[string]string),
	}

	if c != nil {
		data.Name = c.Name

		if r.Method != http.MethodPost {
			data.Label = c.Label
		}
	}

	if r.Method == http.MethodPost {
		if c == nil {
			if data.Name == "" {
				data.Errors["name"] = "db_error_name_required"
			} else if !collection.ValidName(data.Name) {
				data.Errors["name"] = "db_error_name_invalid"
			} else if exists, err := collection.Exists(data.Name); err != nil {
				slog.Error("Error checking collection exists", "error", err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			} else if exists {
				data.Errors["name"] = "db_error_collection_exists"
			}
		}

		if len(data.Errors) > 0 {
			w.WriteHeader(http.StatusBadRequest)
			tpl.Get().Execute(w, "database-collection-edit-form.html", data)
			return
		}

		if c == nil {
			if err := collection.Create(data.Name, data.Label); err != nil {
				slog.Error("Error creating collection", "error", err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		} else if err := collection.UpdateLabel(c, data.Label); err != nil {
			slog.Error("Error updating collection", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		c, err := collection.Get(data.Name)

		if err != nil {
			slog.Error("Error loading collection", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		renderContent(w, r, c)
		return
	}

	tpl.Get().Execute(w, "database-collection-edit.html", struct {
		WindowOptions ui.WindowOptions
		collectionEditData
	}{
		WindowOptions: ui.WindowOptions{
			ID:         "shifu-database-collection-edit",
			TitleTpl:   "database-collection-edit-window-title",
			ContentTpl: "database-collection-edit-window-content",
			MinWidth:   350,
			Overlay:    true,
			Lang:       data.Lang,
		},
		collectionEditData: data,
	})
}

// DeleteCollection renders the dialog to delete a collection.
func DeleteCollection(w http.ResponseWriter, r *http.Request) {
	c, ok := getCollection(w, r)

	if !ok {
		return
	}

	data := deleteData{
		Lang:       tpl.GetUILanguage(r),
		Collection: c,
		Action:     "collection/delete?collection=" + c.Name,
		Confirm:    "db_delete_collection_confirm",
		Name:       c.DisplayLabel(),
		Submit:     "db_delete_collection_submit",
		WindowID:   "shifu-database-collection-delete",
	}

	if r.Method == http.MethodDelete {
		refs, err := collection.ReferencedBy(c)

		if err != nil {
			slog.Error("Error checking collection references", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if len(refs) > 0 {
			data.Error = "db_error_collection_referenced"
			w.WriteHeader(http.StatusBadRequest)
			tpl.Get().Execute(w, "database-delete-form.html", data)
			return
		}

		if err := collection.Delete(c); err != nil {
			slog.Error("Error deleting collection", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		renderContent(w, r, nil)
		return
	}

	renderDeleteWindow(w, data, "db_delete_collection_window_title")
}

type deleteData struct {
	Lang       string
	Collection *collection.Collection
	Action     string
	Confirm    string
	Name       string
	Submit     string
	Error      string
	WindowID   string
	Title      string
}

func renderDeleteWindow(w http.ResponseWriter, data deleteData, title string) {
	data.Title = title
	tpl.Get().Execute(w, "database-delete.html", struct {
		WindowOptions ui.WindowOptions
		deleteData
	}{
		WindowOptions: ui.WindowOptions{
			ID:         data.WindowID,
			TitleTpl:   "database-delete-window-title",
			ContentTpl: "database-delete-window-content",
			MinWidth:   350,
			Overlay:    true,
			Lang:       data.Lang,
		},
		deleteData: data,
	})
}
