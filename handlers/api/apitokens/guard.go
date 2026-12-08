package apitokens

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type contextKey struct{}

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	parts := strings.SplitN(token, "|", 2)
	if len(parts) != 2 || parts[1] == "" {
		return nil, nil
	}

	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || id <= 0 {
		return nil, nil
	}
	secret := parts[1]

	pat, err := model.Query[models.PersonalAccessToken]().Find(r, id)
	if err != nil {
		return nil, nil
	}

	if pat.ExpiresAt != nil && pat.ExpiresAt.Before(time.Now()) {
		return nil, nil
	}

	sum := sha256.Sum256([]byte(secret))
	presentedHash := hex.EncodeToString(sum[:])
	if subtle.ConstantTimeCompare([]byte(presentedHash), []byte(pat.Token)) != 1 {
		return nil, nil
	}

	now := time.Now()
	_ = model.Update(r, &pat, map[string]any{"last_used_at": now})

	ctx := context.WithValue(r.Context(), contextKey{}, &pat)
	*r = *r.WithContext(ctx)

	user, err := model.Query[models.User]().Find(r, pat.UserID)
	if err != nil {
		return nil, err
	}

	return auth.Found(&user, nil)
}

func Token(ctx context.Context) *models.PersonalAccessToken {
	pat, _ := ctx.Value(contextKey{}).(*models.PersonalAccessToken)
	return pat
}
