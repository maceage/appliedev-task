package main

import (
	"net/http"
	"strings"
)

// Middleware and helpers shared across endpoints.

// redirectTrailingSlash sends requests carrying a trailing slash to the
// canonical path, e.g. /operations/ redirects to /operations. 308 is used rather
// than 301 because it obliges clients to keep the method and body, so a
// redirected POST arrives as a POST. "/" is left untouched.
func redirectTrailingSlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) > 1 && strings.HasSuffix(r.URL.Path, "/") {
			target := *r.URL
			target.Path = strings.TrimRight(target.Path, "/")

			// RawPath is only set when it differs from the decoded path, and the
			// redirect is written from the escaped form, so it needs trimming too.
			if target.RawPath != "" {
				target.RawPath = strings.TrimRight(target.RawPath, "/")
			}

			// RequestURI keeps the query string and stays relative, so the
			// client's own scheme and host are preserved.
			http.Redirect(w, r, target.RequestURI(), http.StatusPermanentRedirect)
			return
		}

		next.ServeHTTP(w, r)
	})
}
