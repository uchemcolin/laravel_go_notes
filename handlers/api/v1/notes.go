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

// Index returns the authenticated user's notes as JSON.
func Index(r *web.Request) *web.Response {
	if !apitokens.Can(r, "notes:read") {
		return web.Abort(http.StatusForbidden)
	}

	user := auth.User[models.User](r)

	filters := notes.NoteFilters{}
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

	notesList, err := query.Latest("created_at").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"data":  notesList,
		"total": total,
	})
}

// Store creates a new note and returns it as JSON.
func Store(r *web.Request) *web.Response {
	if !apitokens.Can(r, "notes:write") {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[notes.StoreNote]()
	if err != nil {
		return web.Fail(err)
	}

	user := auth.User[models.User](r)
	note := models.Note{
		UserID: user.ID,
		Title:  form.Title,
		Body:   form.Body,
	}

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

	return web.JSON(note)
}

// Show returns a single note as JSON.
func Show(r *web.Request) *web.Response {
	if !apitokens.Can(r, "notes:read") {
		return web.Abort(http.StatusForbidden)
	}

	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(note)
}

// Update modifies a note and returns it as JSON.
func Update(r *web.Request) *web.Response {
	if !apitokens.Can(r, "notes:write") {
		return web.Abort(http.StatusForbidden)
	}

	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.UpdateNote(&note)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[notes.UpdateNote]()
	if err != nil {
		return web.Fail(err)
	}

	note.Title = form.Title
	note.Body = form.Body

	if form.File != nil {
		if note.FilePath != nil {
			_ = storage.Delete(r, *note.FilePath)
		}
		path, err := form.File.Store(r, storage.Use("public"), "notes")
		if err != nil {
			return web.Fail(err)
		}
		note.FilePath = &path
	} else if form.RemoveFile && note.FilePath != nil {
		_ = storage.Delete(r, *note.FilePath)
		note.FilePath = nil
	}

	if err := model.Save(r, &note); err != nil {
		return web.Fail(err)
	}

	return web.JSON(note)
}

// Destroy deletes a note and returns 204 No Content.
func Destroy(r *web.Request) *web.Response {
	if !apitokens.Can(r, "notes:write") {
		return web.Abort(http.StatusForbidden)
	}

	note, err := model.FromRoute[models.Note](r, "note")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.DeleteNote(&note)); err != nil {
		return web.Fail(err)
	}

	if note.FilePath != nil {
		_ = storage.Delete(r, *note.FilePath)
	}

	if err := model.Delete(r, &note); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
