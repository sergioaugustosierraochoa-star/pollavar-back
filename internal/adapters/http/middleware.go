package httpadapter

import (
	"log"
	"net/http"
)

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("panic recovered path=%s", req.URL.Path)
				writeError(w, http.StatusInternalServerError, "internal_error")
			}
		}()

		next.ServeHTTP(w, req)
	})
}
