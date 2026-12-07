package middleware

import (
	"context"

	"github.com/google/uuid"
)

type userIDContextKey struct{}

// ContextWithUserID сохраняет id пользователя в контексте запроса.
func ContextWithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDContextKey{}, userID)
}

// UserIDFromContext возвращает id пользователя, положенный Guard.Require.
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	v := ctx.Value(userIDContextKey{})
	id, ok := v.(uuid.UUID)
	return id, ok && id != uuid.Nil
}