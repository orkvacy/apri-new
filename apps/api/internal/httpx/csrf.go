package httpx

import "net/http"

// RequireCSRFHeader rejects mutating requests (POST/PUT/PATCH/DELETE) that lack
// the custom header "X-Requested-With: apri". Browsers cannot send a custom
// header cross-origin without a CORS preflight, which blocks forged requests.
func RequireCSRFHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if r.Header.Get("X-Requested-With") != "apri" {
				Error(w, http.StatusForbidden, "csrf", "Header X-Requested-With wajib ada")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
