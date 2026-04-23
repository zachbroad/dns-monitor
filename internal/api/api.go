package api

import (
	"embed"
	"encoding/json"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/zachbroad/dns-monitor/internal/store"
)

//go:embed templates/*.html
var tmplFS embed.FS

type Server struct {
	store *store.Store
	tmpl  *template.Template
}

func New(s *store.Store) (*Server, error) {
	t, err := template.New("").Funcs(template.FuncMap{
		"fmtTime": func(t time.Time) string { return t.Local().Format("15:04:05") },
		"statusClass": func(c store.Check) string {
			if c.Error != "" {
				return "err"
			}
			return "ok"
		},
	}).ParseFS(tmplFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{store: s, tmpl: t}, nil
}

func (srv *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", srv.index)
	mux.HandleFunc("GET /partials/status", srv.partialStatus)
	mux.HandleFunc("GET /partials/recent", srv.partialRecent)
	mux.HandleFunc("GET /api/checks", srv.apiChecks)
	mux.HandleFunc("GET /api/status", srv.apiStatus)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	return mux
}

func (srv *Server) index(w http.ResponseWriter, r *http.Request) {
	if err := srv.tmpl.ExecuteTemplate(w, "index.html", nil); err != nil {
		slog.Error("render index", "err", err)
	}
}

func (srv *Server) partialStatus(w http.ResponseWriter, r *http.Request) {
	checks, err := srv.store.LatestPerTarget(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err := srv.tmpl.ExecuteTemplate(w, "status.html", checks); err != nil {
		slog.Error("render status", "err", err)
	}
}

func (srv *Server) partialRecent(w http.ResponseWriter, r *http.Request) {
	checks, err := srv.store.Recent(r.Context(), 50)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err := srv.tmpl.ExecuteTemplate(w, "recent.html", checks); err != nil {
		slog.Error("render recent", "err", err)
	}
}

func (srv *Server) apiChecks(w http.ResponseWriter, r *http.Request) {
	checks, err := srv.store.Recent(r.Context(), 100)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, checks)
}

func (srv *Server) apiStatus(w http.ResponseWriter, r *http.Request) {
	checks, err := srv.store.LatestPerTarget(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, checks)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
