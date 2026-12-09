// Package mails contains application email templates and message builders.
package mails

import (
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/mail"
)

// Welcome represents the welcome email sent to newly registered users.
type Welcome struct {
	Name string
}

// Build constructs the welcome email message using the application's
// configured mail template, recipient details, and application URL.
func (m Welcome) Build() mail.Message {
	return mail.Message{
		// Set a personalized subject using the recipient's name.
		Subject: fmt.Sprintf("Welcome to Laravel Notes, %s!", m.Name),

		// Specify the email template used to render the message body.
		View: "mails.welcome",

		// Provide the data required by the email template.
		Data: map[string]string{
			// Recipient's name for personalized email content.
			"Name": m.Name,

			// Application URL loaded from the application configuration.
			"AppURL": config.Default().App.URL,
		},
	}
}
