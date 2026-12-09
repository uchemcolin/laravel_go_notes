// Package notes contains handlers for creating, retrieving, updating,
// and deleting notes, including optional image attachment management.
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

// NoteFilters defines the supported query parameters for filtering notes.
type NoteFilters struct {
	Q string `json:"q"`
}

// StoreNote defines the input fields required to create a new note.
// It also supports an optional image attachment.
type StoreNote struct {
	Title string      `json:"title"`
	Body  string      `json:"body"`
	File  *web.Upload `json:"file"` // Optional image attachment.
}

// Rules defines the validation rules for creating a note.
// The title and body are required, while the optional attachment
// must be a valid image not exceeding 2 MB.
func (f *StoreNote) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
		rule.Field(&f.File, rule.Image, rule.Max(2048)), // 2 MB maximum, images only.
	)
}

// UpdateNote defines the input fields for updating an existing note.
// It extends the creation fields with an option to remove an existing attachment.
type UpdateNote struct {
	Title      string      `json:"title"`
	Body       string      `json:"body"`
	File       *web.Upload `json:"file"`
	RemoveFile bool        `json:"remove_file"`
}

// Rules defines the validation rules for updating a note.
// The title and body are required, while the optional replacement image
// must be a valid image not exceeding 2 MB.
func (f *UpdateNote) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
		rule.Field(&f.File, rule.Image, rule.Max(2048)),
	)
}

// Index retrieves the authenticated user's notes with optional search
// filtering and pagination, then renders the notes listing page.
func Index(r *web.Request) *web.Response {
	// Retrieve the currently authenticated user.
	user := auth.User[models.User](r)

	// Parse the search query parameters from the request URL.
	filters := NoteFilters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	// Build a query restricted to notes owned by the authenticated user.
	query := model.Query[models.Note]().WhereEq("user_id", user.ID)

	// Apply search filtering when a search term is provided.
	// Search matches notes by either title or body.
	if filters.Q != "" {
		query = query.WhereLike("title", "%"+filters.Q+"%", false).
			OrWhereLike("body", "%"+filters.Q+"%", false)
	}

	// Retrieve the total number of matching notes before pagination.
	total, err := query.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	// Retrieve the latest notes using pagination.
	notes, err := query.Latest("created_at").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	// Render the notes listing page with the retrieved notes and total count.
	return inertia.Render("Notes/Index", inertia.Props{
		"notes": notes,
		"total": total,
	})
}

// Store validates the submitted note details, creates a new note
// for the authenticated user, and stores an optional image attachment.
func Store(r *web.Request) *web.Response {
	// Validate the incoming note creation request.
	form, err := r.Validate[StoreNote]()
	if err != nil {
		return web.Fail(err)
	}

	// Retrieve the authenticated user and associate the note with them.
	user := auth.User[models.User](r)
	note := models.Note{
		UserID: user.ID,
		Title:  form.Title,
		Body:   form.Body,
	}

	// Store the uploaded image on the public disk when provided.
	if form.File != nil {
		path, err := form.File.Store(r, storage.Use("public"), "notes")
		if err != nil {
			return web.Fail(err)
		}

		// Associate the stored file path with the note.
		note.FilePath = &path
	}

	// Persist the new note in the database.
	if err := model.Create(r, &note); err != nil {
		return web.Fail(err)
	}

	// Redirect to the notes listing page after successful creation.
	return web.Redirect("/notes")
}

// Show retrieves a single note and renders its details page.
// Access is restricted to users authorized to view the requested note.
func Show(r *web.Request) *web.Response {
	// Resolve the requested note from the route parameter.
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	// Verify that the authenticated user is authorized to access this note.
	if err := auth.Authorize(r, policies.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	// Render the note details page with the retrieved note.
	return inertia.Render("Notes/Show", inertia.Props{"note": note})
}

// ShowEdit retrieves a note and renders its edit form.
// Only users authorized to update the note can access this page.
func ShowEdit(r *web.Request) *web.Response {
	// Resolve the requested note from the route parameter.
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	// Ensure the authenticated user is authorized to update this note.
	if err := auth.Authorize(r, policies.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	// Render the edit page with the existing note details.
	return inertia.Render("Notes/Edit", inertia.Props{"note": note})
}

// Update modifies an existing note and handles optional image replacement
// or removal before saving the changes to the database.
func Update(r *web.Request) *web.Response {
	// Resolve the requested note from the route parameter.
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	// Ensure the authenticated user is authorized to update this note.
	if err := auth.Authorize(r, policies.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	// Validate the submitted note update details.
	form, err := r.Validate[UpdateNote]()
	if err != nil {
		return web.Fail(err)
	}

	// Apply the updated title and body.
	note.Title = form.Title
	note.Body = form.Body

	// Handle attachment replacement or removal.
	if form.File != nil {
		// Remove the previous attachment if one exists.
		if note.FilePath != nil {
			_ = storage.Delete(r, *note.FilePath)
		}

		// Store the replacement image on the public disk.
		path, err := form.File.Store(r, storage.Use("public"), "notes")
		if err != nil {
			return web.Fail(err)
		}

		// Update the note with the new attachment path.
		note.FilePath = &path

	} else if form.RemoveFile && note.FilePath != nil {
		// Remove the existing attachment when explicitly requested.
		_ = storage.Delete(r, *note.FilePath)
		note.FilePath = nil
	}

	// Persist the updated note in the database.
	if err := model.Save(r, &note); err != nil {
		return web.Fail(err)
	}

	// Redirect to the updated note's details page.
	return web.Redirect("/notes/" + strconv.FormatInt(note.ID, 10))
}

// Destroy deletes a note and its associated image attachment, if present.
// Only users authorized to delete the requested note can perform this action.
func Destroy(r *web.Request) *web.Response {
	// Resolve the requested note from the route parameter.
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	// Verify that the authenticated user is authorized to delete this note.
	if err := auth.Authorize(r, policies.DeleteNote(&note)); err != nil {
		return web.Fail(err)
	}

	// Remove the associated image attachment from storage, if one exists.
	if note.FilePath != nil {
		_ = storage.Delete(r, *note.FilePath)
	}

	// Delete the note from the database.
	if err := model.Delete(r, &note); err != nil {
		return web.Fail(err)
	}

	// Redirect to the notes listing page after successful deletion.
	return web.Redirect("/notes")
}
