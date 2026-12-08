// Package notes contains handlers for notes CRUD operations.
package notes

import (
	"strconv"

	"app/models"
	"app/policies"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// NoteFilters defines query string parameters for the notes index.
type NoteFilters struct {
	Q string `json:"q"`
}

// StoreNote defines the input for creating a note (with optional file).
type StoreNote struct {
	Title string      `json:"title"`
	Body  string      `json:"body"`
	File  *web.Upload `json:"file"` // Optional image upload
}

func (f *StoreNote) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
		rule.Field(&f.File, rule.Image, rule.Max(2048)), // 2MB max, images only
	)
}

// UpdateNote extends StoreNote with a flag to remove the existing file.
type UpdateNote struct {
	Title      string      `json:"title"`
	Body       string      `json:"body"`
	File       *web.Upload `json:"file"`
	RemoveFile bool        `json:"remove_file"`
}

func (f *UpdateNote) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
		rule.Field(&f.File, rule.Image, rule.Max(2048)),
	)
}

// Index lists notes with optional search and pagination.
func Index(r *web.Request) *web.Response {
	user := auth.User[models.User](r)

	filters := NoteFilters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Note]().WhereEq("user_id", user.ID)
	if filters.Q != "" {
		query = query.WhereLike("title", "%"+filters.Q+"%", false).
			OrWhereLike("body", "%"+filters.Q+"%", false)
	}

	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	notes, err := query.Latest("created_at").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notes/Index", inertia.Props{
		"notes": notes,
		"total": total,
	})
}

// Store creates a new note, saving an optional uploaded image.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreNote]()
	if err != nil {
		return web.Fail(err)
	}

	user := auth.User[models.User](r)
	note := models.Note{
		UserID: user.ID,
		Title:  form.Title,
		Body:   form.Body,
	}

	// Save the uploaded file if present.
	if form.File != nil {
		path, err := form.File.Store(r, storage.Use("public"), "notes")
		if err != nil {
			return web.Fail(err)
		}
		note.FilePath = &path
	}

	if err := model.Create(r, &note); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/notes")
}

// Show displays a single note (ownership checked via policy).
func Show(r *web.Request) *web.Response {
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notes/Show", inertia.Props{"note": note})
}

// ShowEdit renders the edit form for a note.
func ShowEdit(r *web.Request) *web.Response {
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notes/Edit", inertia.Props{"note": note})
}

// Update modifies a note, handling file replacement or removal.
func Update(r *web.Request) *web.Response {
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateNote]()
	if err != nil {
		return web.Fail(err)
	}

	note.Title = form.Title
	note.Body = form.Body

	// Handle file replacement or removal.
	if form.File != nil {
		// Delete the old file if it exists.
		if note.FilePath != nil {
			_ = storage.Delete(r, *note.FilePath)
		}
		path, err := form.File.Store(r, storage.Use("public"), "notes")
		if err != nil {
			return web.Fail(err)
		}
		note.FilePath = &path
	} else if form.RemoveFile && note.FilePath != nil {
		// Remove the existing file.
		_ = storage.Delete(r, *note.FilePath)
		note.FilePath = nil
	}

	if err := model.Save(r, &note); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/notes/" + strconv.FormatInt(note.ID, 10))
}

// Destroy deletes a note, including its uploaded file.
func Destroy(r *web.Request) *web.Response {
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteNote(&note)); err != nil {
		return web.Fail(err)
	}

	// Delete the associated file, if any.
	if note.FilePath != nil {
		_ = storage.Delete(r, *note.FilePath)
	}

	if err := model.Delete(r, &note); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/notes")
}
