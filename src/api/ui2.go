// Package api src/api/ui2.go c3-coin-api
package api

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/klauspost/compress/gzhttp"
)

// HandlerClient is a client of the API that h serves, calling h in process
// instead of over the network. host is the Host its requests carry.
func HandlerClient(h http.Handler, host string) *Client {
	return &Client{
		Addr:       "http://" + host + "/",
		HTTPClient: &http.Client{Transport: localTransport{h}},
	}
}

// mountUI2 serves the page handler that build makes at the site root. Its
// client calls this mux in process, so the pages go through the same API
// set, auth and CSRF checks as any other client, without a network round
// trip.
func mountUI2(mux *http.ServeMux, c muxConfig, build func(*Client) http.Handler) {
	client := HandlerClient(mux, c.host)
	client.SetAuth(c.username, c.password)
	h := build(client)
	if !c.disableCSP {
		h = CSPHandler(h, ContentSecurityPolicy)
	}
	h = CSRFCheck(apiVersion1, c.disableCSRF, h)
	if !c.disableHeaderCheck {
		h = ui2HeaderCheck(c, h)
	}
	h = basicAuth(apiVersion1, c.username, c.password, "skycoin daemon", h)
	mux.Handle("/", gzhttp.GzipHandler(h))
	mux.Handle("/ui2/", MovedPrefix("/ui2", ""))
}

// AngularPrefix is where the Angular wallet was served before ui2 replaced it.
const AngularPrefix = "/angular"

// angularSafetyWorker is Angular's safety-worker.js. It replaces a service
// worker the Angular wallet registered, unregisters it and drops its caches.
//
//go:embed angular-safety-worker.js
var angularSafetyWorker []byte

// AngularRedirect answers the paths the Angular wallet used. A page below
// AngularPrefix moves to the site root with a 301. The browser keeps the
// fragment, such as #/send, and ui2.js opens the matching page. The Angular
// service workers, at the root and below AngularPrefix, get the safety
// worker, since a browser does not follow a redirect for a worker script.
func AngularRedirect(mux *http.ServeMux) {
	worker := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(angularSafetyWorker) //nolint:errcheck
	}
	mux.HandleFunc("/ngsw-worker.js", worker)
	mux.HandleFunc(AngularPrefix+"/ngsw-worker.js", worker)
	mux.Handle(AngularPrefix+"/", http.RedirectHandler("/", http.StatusMovedPermanently))
}

// MovedPrefix redirects a request below from to the same path below to,
// keeping the query.
func MovedPrefix(from, to string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean(to + "/" + strings.TrimPrefix(r.URL.Path, from))
		if r.URL.RawQuery != "" {
			p += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, p, http.StatusMovedPermanently) //nolint:gosec // p is a cleaned path on this host
	})
}

// ui2HeaderCheck always checks the Host header against DNS rebinding, and
// checks Origin and Referer on writes only, so a link from another site can
// still open a page.
func ui2HeaderCheck(c muxConfig, h http.Handler) http.Handler {
	hosted := hostCheck(apiVersion1, c.host, c.hostWhitelist, h)
	checked := originRefererCheck(apiVersion1, c.host, c.hostWhitelist, hosted)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			hosted.ServeHTTP(w, r)
			return
		}
		checked.ServeHTTP(w, r)
	})
}

// localTransport answers a request by calling a handler in process.
type localTransport struct{ h http.Handler }

func (t localTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	if r.Body == nil {
		r.Body = http.NoBody
	}
	rec := &recorder{header: http.Header{}, status: http.StatusOK}
	t.h.ServeHTTP(rec, r)
	return &http.Response{
		Status:        fmt.Sprintf("%d %s", rec.status, http.StatusText(rec.status)),
		StatusCode:    rec.status,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        rec.header,
		Body:          io.NopCloser(&rec.body),
		ContentLength: int64(rec.body.Len()),
		Request:       req,
	}, nil
}

type recorder struct {
	header      http.Header
	body        bytes.Buffer
	status      int
	wroteHeader bool
}

func (r *recorder) Header() http.Header { return r.header }

func (r *recorder) WriteHeader(code int) {
	if !r.wroteHeader {
		r.status, r.wroteHeader = code, true
	}
}

func (r *recorder) Write(b []byte) (int, error) {
	r.wroteHeader = true
	return r.body.Write(b)
}
