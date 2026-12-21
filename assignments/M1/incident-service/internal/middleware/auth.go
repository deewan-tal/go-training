package middleware

import (
	"incident-service/internal/auth"
	"net/http"
)

func JWT(next http.Handler) http.Handler {
	return auth.ValidateAccessToken(next)
}
