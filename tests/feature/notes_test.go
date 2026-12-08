package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

// Verify that unauthenticated users are redirected to the login page.
func TestGuestsAreRedirectedFromNotes(t *testing.T) {
	client := tests.New(t)
	client.Get("/notes").AssertRedirect("/login")
}

// Verify that users cannot view others' notes.
func TestUsersCannotViewOthersNotes(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	note := client.Create(factories.Note.For("user", owner))

	client.ActingAs(&other).Get(fmt.Sprintf("/notes/%d", note.ID)).AssertForbidden()
}

// Verify that users cannot update others' notes.
func TestUsersCannotUpdateOthersNotes(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	note := client.Create(factories.Note.For("user", owner))

	client.ActingAs(&other).Put(fmt.Sprintf("/notes/%d", note.ID), url.Values{
		"title": {"Hacked"},
		"body":  {"Nope"},
	}).AssertForbidden()
}

// Verify that users cannot delete others' notes.
func TestUsersCannotDeleteOthersNotes(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	note := client.Create(factories.Note.For("user", owner))

	client.ActingAs(&other).Delete(fmt.Sprintf("/notes/%d", note.ID)).AssertForbidden()
	client.AssertModelExists(&note) // Confirm the note still exists
}
