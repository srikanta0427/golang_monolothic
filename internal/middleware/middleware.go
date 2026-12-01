package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

func RequestId(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == ""{
			id = uuid.NewString()
		}
		w.Header().Add("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), "requestCTXId",id)
		next.ServeHTTP(w,r.WithContext(ctx))
	})
}
