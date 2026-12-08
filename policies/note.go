package policies

import (
	"context"

	"app/models"

	"go.laravel.com/auth"
)

// UpdateNote allows only the note's owner to update it.
func UpdateNote(note *models.Note) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == note.UserID)
	}
}

// DeleteNote allows only the note's owner to delete it.
func DeleteNote(note *models.Note) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.ID == note.UserID)
	}
}
