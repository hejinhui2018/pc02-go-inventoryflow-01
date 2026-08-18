package httpapi

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/report"
	"github.com/hejinhui2018/pc02-go-inventoryflow-01/internal/service"
)

//go:embed web/*
var webAssets embed.FS

type Server struct {
	app     *service.App
	reports *report.Builder
	mux     *http.ServeMux
	started time.Time
}

func New(app *service.App) *Server {
	s := &Server{app: app, reports: report.New(app.Repository(), nil), mux: http.NewServeMux(), started: time.Now().UTC()}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Cache-Control", "no-store")
		s.mux.ServeHTTP(w, r)
	})
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.health)
	s.mux.HandleFunc("/api/skus", s.skus)
	s.mux.HandleFunc("/api/warehouses", s.warehouses)
	s.mux.HandleFunc("/api/movements", s.movements)
	s.mux.HandleFunc("/api/counts", s.counts)
	s.mux.HandleFunc("/api/counts/", s.countAction)
	s.mux.HandleFunc("/api/reconciliations", s.reconciliations)
	s.mux.HandleFunc("/api/reconciliations/", s.reconciliationAction)
	s.mux.HandleFunc("/api/dashboard", s.dashboard)
	s.mux.HandleFunc("/api/variances", s.variances)
	s.mux.HandleFunc("/api/audit", s.audit)
	content, _ := fs.Sub(webAssets, "web")
	s.mux.Handle("/", spaFileServer(http.FS(content)))
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": "inventoryflow", "started_at": s.started, "uptime_seconds": int64(time.Since(s.started).Seconds())})
}

func spaFileServer(files http.FileSystem) http.Handler {
	server := http.FileServer(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		if file, err := files.Open(path); err == nil {
			_ = file.Close()
			server.ServeHTTP(w, r)
			return
		}
		r.URL.Path = "/"
		server.ServeHTTP(w, r)
	})
}
