package middleware

import "net/http"

func SecureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'fonts.googleapi.com'; font-src 'fonts.gstatic.com' ")
		w.Header().Set("Refferer-Policy", "orgin-when-cross-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "deny")
		w.Header().Set("X-XXS-Protection", "0")
		next.ServeHTTP(w, r)
	})
}
