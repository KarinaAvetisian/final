package api

import "net/http"

func SigninHandler(w http.ResponseWriter, r *http.Request) { w.Write([]byte("stub signin")) }

type AppConfig struct {
	Password string
}

var Config AppConfig

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}
