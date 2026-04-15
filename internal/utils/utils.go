package utils

import (
	"context"
	"fmt"

	"agrodrone/internal/interceptor"
	"agrodrone/internal/service/jwt"
)

func ExtractUserClaims(ctx context.Context) (jwt.UserClaims, error) {
	claims, ok := ctx.Value(interceptor.UserClaimsKey).(jwt.UserClaims)
	if !ok {
		return jwt.UserClaims{}, fmt.Errorf("user claims not found in context")
	}
	return claims, nil
}
