// mails/welcome.go
package mails

import (
	"fmt"

	"go.laravel.com/config"
	"go.laravel.com/mail"
)

type Welcome struct {
	Name string
}

func (m Welcome) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Welcome to Laravel Notes, %s!", m.Name),
		View:    "mails.welcome",
		Data: map[string]string{
			"Name":   m.Name,
			"AppURL": config.Default().App.URL, // or config.From(ctx).App.URL
		},
	}
}
