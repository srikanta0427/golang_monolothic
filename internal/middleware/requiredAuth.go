package middleware

import (
	// "context"
	"context"
	"errors"
	"net/http"

	// "github.com/google/uuid"
	"github.com/golang-jwt/jwt/v5"
	httpx "github.com/srikanta0427/listing_app/internal/htttpx"
)

const (
	authrization = "Authorization"
)

type AuthCliams struct {
	jwt.RegisteredClaims
}

func RequiredAuth(next http.Handler, secret string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		ctx := r.Context()
		authHeader := r.Header.Get(authrization)
		if authHeader == ""{
			httpx.Error(w,http.StatusUnauthorized,"no jwt token found","err")
			return
		}
		var claims AuthCliams
		_, err := jwt.ParseWithClaims(authHeader, &claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return secret, nil
		}, jwt.WithValidMethods([]string{"HS256"}))

		if err != nil {
			httpx.Error(w,http.StatusUnauthorized,"invalid jwt token","err")
			return
		}

		ctxwithuserId := context.WithValue(ctx, "userId", claims.Subject)

		next.ServeHTTP(w,r.WithContext(ctxwithuserId))
	})
}
