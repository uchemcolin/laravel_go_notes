package apitokens

import (
	"encoding/json"

	"go.laravel.com/web"
)

func Can(r *web.Request, ability string) bool {
	pat := Token(r)
	if pat == nil || pat.Abilities == nil {
		return false
	}

	var abilities []string
	if err := json.Unmarshal([]byte(*pat.Abilities), &abilities); err != nil {
		return false
	}

	for _, a := range abilities {
		if a == ability {
			return true
		}
	}
	return false
}
