// database/factories/note.go
package factories

import (
	"app/models"

	"go.laravel.com/factory"
)

var Note = factory.New(func(fake *factory.Faker) models.Note {
	return models.Note{
		Title: fake.Sentence(),
		Body:  fake.Paragraph(),
	}
})
