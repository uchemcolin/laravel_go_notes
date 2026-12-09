// Package models contains the application's database models and their relationships.
package models

import "time"

// Note represents a note created and owned by a user.
// It includes the note content, optional image attachment,
// timestamps, and its associated user relationship.
type Note struct {
	// Unique identifier for the note.
	ID int64 `json:"id"`

	// ID of the user who owns the note.
	UserID int64 `json:"user_id"`

	// Title of the note.
	Title string `json:"title"`

	// Main content or body of the note.
	Body string `json:"body"`

	// Optional path to the uploaded image attachment.
	// Omitted from JSON when no file is associated with the note.
	FilePath *string `json:"file_path,omitzero"`

	// Timestamp indicating when the note was created.
	CreatedAt time.Time `json:"created_at"`

	// Timestamp indicating when the note was last updated.
	UpdatedAt time.Time `json:"updated_at"`

	// Associated user who owns the note.
	// Defines a belongs-to relationship between the note and user models.
	// Omitted from JSON when the relationship is not populated.
	User *User `json:"user,omitzero" model:"belongs_to"`
}
