// Package commands cmd/explorer/commands/angular_redirect.go c4-ui-explorer
package commands

import (
	"net/http"
	"regexp"
	"strings"
)

// angularPrefixes held the Angular explorer, at /angular/ beside ui2 and at
// /classic/ before that. Bookmarks there redirect to the same ui2 page.
var angularPrefixes = []string{"/angular", "/classic"}

// angularRoutes are the Angular /app/<route> paths (explorer/src/app/app.module.ts)
// with the fewest and most path segments each takes after "app".
var angularRoutes = map[string]struct{ min, max int }{
	"blocks":                  {1, 2},
	"block":                   {2, 2},
	"address":                 {2, 3},
	"transaction":             {2, 2},
	"unconfirmedtransactions": {1, 1},
	"richlist":                {1, 2},
	"unspent":                 {2, 2},
	"search":                  {2, 2},
}

var angularSegmentRE = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// angularRedirect answers a path below an Angular prefix with a 301 to the
// ui2 page of the same route.
func angularRedirect(prefix string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, angularPathUI2(strings.TrimPrefix(r.URL.Path, prefix)), http.StatusMovedPermanently)
	})
}

// angularPathUI2 maps an Angular route such as /app/block/5 to its ui2 path.
// A segment outside [A-Za-z0-9_-] ends the route, and an unknown route gives /.
func angularPathUI2(route string) string {
	var seg []string
	for _, s := range strings.Split(strings.Trim(route, "/"), "/") {
		if !angularSegmentRE.MatchString(s) {
			break
		}
		seg = append(seg, s)
	}
	if len(seg) < 2 || seg[0] != "app" {
		return "/"
	}
	n, ok := angularRoutes[seg[1]]
	if !ok || len(seg)-1 < n.min {
		return "/"
	}
	if len(seg)-1 > n.max {
		seg = seg[:n.max+1]
	}
	return "/" + strings.Join(seg, "/")
}
