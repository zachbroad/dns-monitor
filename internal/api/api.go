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
		"fmtTime": func(t time.Time) string {
			if t.IsZero() {
				return "—"
			}
			return t.Local().Format("15:04:05")
		},
		"fmtDateTime": func(t time.Time) string {
			if t.IsZero() {
				return "—"
			}
			return t.Local().Format("2006-01-02 15:04:05")
		},
		"statusClass": func(c store.Check) string {
			if c.Error != "" {
				return "err"
			}
			return "ok"
		},
		"pct": func(n, d int64) string {
			if d == 0 {
				return "—"
			}
			return formatFloat(float64(n) / float64(d) * 100)
		},
		"fmtFloat": formatFloat,
	}).ParseFS(tmplFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{store: s, tmpl: t}, nil
}

func (srv *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", srv.index)
	mux.HandleFunc("GET /targets/{name}", srv.target)
	mux.HandleFunc("GET /partials/status", srv.partialStatus)
	mux.HandleFunc("GET /partials/recent", srv.partialRecent)
	mux.HandleFunc("GET /partials/target/{name}", srv.partialTarget)
	mux.HandleFunc("GET /api/checks", srv.apiChecks)
	mux.HandleFunc("GET /api/status", srv.apiStatus)
	mux.HandleFunc("GET /api/targets/{name}", srv.apiTarget)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	return mux
}

func (srv *Server) index(w http.ResponseWriter, r *http.Request) {
	if err := srv.tmpl.ExecuteTemplate(w, "index.html", nil); err != nil {
		slog.Error("render index", "err", err)
	}
}

func (srv *Server) target(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := srv.tmpl.ExecuteTemplate(w, "target.html", map[string]any{"Name": name}); err != nil {
		slog.Error("render target", "err", err)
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

func (srv *Server) partialTarget(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	data, err := srv.targetData(r, name)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err := srv.tmpl.ExecuteTemplate(w, "target_detail.html", data); err != nil {
		slog.Error("render target detail", "err", err)
	}
}

func (srv *Server) targetData(r *http.Request, name string) (map[string]any, error) {
	history, err := srv.store.ByTarget(r.Context(), name, 100)
	if err != nil {
		return nil, err
	}
	stats, err := srv.store.StatsFor(r.Context(), name)
	if err != nil {
		return nil, err
	}
	var latest *store.Check
	if len(history) > 0 {
		latest = &history[0]
	}
	return map[string]any{
		"Name":    name,
		"Latest":  latest,
		"Stats":   stats,
		"History": history,
	}, nil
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

func (srv *Server) apiTarget(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	history, err := srv.store.ByTarget(r.Context(), name, 100)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	stats, err := srv.store.StatsFor(r.Context(), name)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"stats": stats, "history": history})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

