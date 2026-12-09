package v1

import (
	"net/http"

	"app/handlers/api/apitokens"
	"app/handlers/notes"
	"app/models"
	"app/policies"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// Index returns a paginated list of the authenticated user's notes as JSON.
// It supports optional search filters and requires the notes:read permission.
func Index(r *web.Request) *web.Response {
	// Ensure the API token has permission to read notes.
	if !apitokens.Can(r, "notes:read") {
		return web.Abort(http.StatusForbidden)
	}

	// Retrieve the currently authenticated user.
	user := auth.User[models.User](r)

	// Parse and validate the query parameters into the note filters.
	filters := notes.NoteFilters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	// Build a query restricted to notes owned by the authenticated user.
	query := model.Query[models.Note]().WhereEq("user_id", user.ID)

	// Apply a search filter when a search query is provided.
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
	notesList, err := query.Latest("created_at").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	// Return the paginated notes and total matching record count.
	return web.JSON(map[string]any{
		"data":  notesList,
		"total": total,
	})
}

// Store creates a new note for the authenticated user and returns it as JSON.
// It supports optional file uploads and requires the notes:write permission.
func Store(r *web.Request) *web.Response {
	// Ensure the API token has permission to create notes.
	if !apitokens.Can(r, "notes:write") {
		return web.Abort(http.StatusForbidden)
	}

	// Validate the incoming request against the note creation rules.
	form, err := r.Validate[notes.StoreNote]()
	if err != nil {
		return web.Fail(err)
	}

	// Retrieve the authenticated user and associate the new note with them.
	user := auth.User[models.User](r)
	note := models.Note{
		UserID: user.ID,
		Title:  form.Title,
		Body:   form.Body,
	}

	// Store the uploaded file on the public disk when one is provided.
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

	// Return the newly created note as JSON.
	return web.JSON(note)
}

// Show retrieves a single note by its route parameter and returns it as JSON.
// Access is restricted to users authorized to update the requested note.
func Show(r *web.Request) *web.Response {
	// Ensure the API token has permission to read notes.
	if !apitokens.Can(r, "notes:read") {
		return web.Abort(http.StatusForbidden)
	}

	// Resolve the note from the route parameter.
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	// Verify that the authenticated user is authorized to access this note.
	if err := auth.Authorize(r, policies.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	// Return the requested note as JSON.
	return web.JSON(note)
}

// Update modifies an existing note and returns the updated record as JSON.
// It supports file replacement and removal and requires the notes:write permission.
func Update(r *web.Request) *web.Response {
	// Ensure the API token has permission to modify notes.
	if !apitokens.Can(r, "notes:write") {
		return web.Abort(http.StatusForbidden)
	}

	// Resolve the note from the route parameter.
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	// Ensure the authenticated user is authorized to update this note.
	if err := auth.Authorize(r, policies.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	// Validate the incoming request against the note update rules.
	form, err := r.Validate[notes.UpdateNote]()
	if err != nil {
		return web.Fail(err)
	}

	// Apply the validated title and body updates.
	note.Title = form.Title
	note.Body = form.Body

	// Replace the existing attachment when a new file is uploaded.
	if form.File != nil {
		// Remove the previous attachment if one exists.
		if note.FilePath != nil {
			_ = storage.Delete(r, *note.FilePath)
		}

		// Store the replacement file on the public disk.
		path, err := form.File.Store(r, storage.Use("public"), "notes")
		if err != nil {
			return web.Fail(err)
		}

		// Update the note with the new file path.
		note.FilePath = &path

		// Remove the existing attachment when explicitly requested.
	} else if form.RemoveFile && note.FilePath != nil {
		_ = storage.Delete(r, *note.FilePath)
		note.FilePath = nil
	}

	// Persist the updated note in the database.
	if err := model.Save(r, &note); err != nil {
		return web.Fail(err)
	}

	// Return the updated note as JSON.
	return web.JSON(note)
}

// Destroy deletes a note and its associated attachment, if present.
// It requires the notes:write permission and returns 204 No Content on success.
func Destroy(r *web.Request) *web.Response {
	// Ensure the API token has permission to delete notes.
	if !apitokens.Can(r, "notes:write") {
		return web.Abort(http.StatusForbidden)
	}

	// Resolve the note from the route parameter.
	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	// Ensure the authenticated user is authorized to delete this note.
	if err := auth.Authorize(r, policies.DeleteNote(&note)); err != nil {
		return web.Fail(err)
	}

	// Remove the associated attachment from storage, if one exists.
	if note.FilePath != nil {
		_ = storage.Delete(r, *note.FilePath)
	}

	// Delete the note from the database.
	if err := model.Delete(r, &note); err != nil {
		return web.Fail(err)
	}

	// Return an empty 204 No Content response.
	return web.NoContent()
}
