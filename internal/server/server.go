// Package server wires the HTTP JSON API to the driver registry.
//
// The server binds to 127.0.0.1 only. It is a local developer console, not a
// multi-user service: do not expose it on a routable interface.
package server

import (
	"context"
	"crypto/rand"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"sync"
	"time"

	"github.com/18710603308/thincloud-console/internal/config"
	"github.com/18710603308/thincloud-console/internal/driver"
	"github.com/18710603308/thincloud-console/internal/registry"
)

// Server holds the profile store and active sessions.
type Server struct {
	store    *config.Store
	staticFS fs.FS

	mu       sync.Mutex
	sessions map[string]*session
}

type session struct {
	drv driver.Driver
	mu  sync.Mutex
}

// New builds a Server. staticFS serves the embedded frontend bundle.
func New(store *config.Store, staticFS fs.FS) *Server {
	return &Server{
		store:    store,
		staticFS: staticFS,
		sessions: map[string]*session{},
	}
}

// Router returns the configured http.Handler.
func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/profiles", s.handleListProfiles)
	mux.HandleFunc("PUT /api/profiles/{name}", s.handleSaveProfile)
	mux.HandleFunc("DELETE /api/profiles/{name}", s.handleDeleteProfile)

	mux.HandleFunc("POST /api/sessions", s.handleCreateSession)
	mux.HandleFunc("DELETE /api/sessions/{sid}", s.handleDeleteSession)
	mux.HandleFunc("GET /api/sessions/{sid}/databases", s.handleDatabases)
	mux.HandleFunc("GET /api/sessions/{sid}/tables", s.handleTables)
	mux.HandleFunc("GET /api/sessions/{sid}/columns", s.handleColumns)
	mux.HandleFunc("POST /api/sessions/{sid}/query", s.handleQuery)
	mux.HandleFunc("GET /api/sessions/{sid}/export", s.handleExport)

	mux.HandleFunc("GET /", s.handleStatic)
	return mux
}

// ListenAndServe starts the loop until ctx is cancelled.
func (s *Server) ListenAndServe(ctx context.Context, addr string) error {
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           s.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()
	err := httpServer.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

// ---------------------------------------------------------------------------
// plumbing

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, msg string, status int) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}

func readBody(w http.ResponseWriter, r *http.Request, out any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(out); err != nil {
		writeErr(w, "invalid JSON body: "+err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

// ---------------------------------------------------------------------------
// health & profiles

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": "up"})
}

func (s *Server) handleListProfiles(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"profiles": config.Mask(s.store.Load()),
	})
}

func (s *Server) handleSaveProfile(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		writeErr(w, "profile name required", http.StatusBadRequest)
		return
	}
	var p config.Profile
	if !readBody(w, r, &p) {
		return
	}
	if p.Kind == "" {
		p.Kind = "mysql"
	}
	if err := s.store.Save(name, p); err != nil {
		writeErr(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": name})
}

func (s *Server) handleDeleteProfile(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	existed := s.store.Delete(name)
	if !existed {
		writeErr(w, "profile not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// ---------------------------------------------------------------------------
// sessions

type connectRequest struct {
	ProfileName string          `json:"profile_name"`
	Profile     *config.Profile `json:"profile"`
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var req connectRequest
	if !readBody(w, r, &req) {
		return
	}

	profiles := s.store.Load()
	var profile config.Profile
	found := false
	if req.ProfileName != "" {
		if saved, ok := profiles[req.ProfileName]; ok {
			profile = saved
			found = true
		}
	}
	if req.Profile != nil {
		overlay := *req.Profile
		// Non-empty inline fields override the saved profile.
		if found {
			if overlay.Host != "" {
				profile.Host = overlay.Host
			}
			if overlay.Port != 0 {
				profile.Port = overlay.Port
			}
			if overlay.User != "" {
				profile.User = overlay.User
			}
			if overlay.Password != "" {
				profile.Password = overlay.Password
			}
			if overlay.Database != "" {
				profile.Database = overlay.Database
			}
			if overlay.Kind != "" {
				profile.Kind = overlay.Kind
			}
		} else {
			profile = overlay
			found = true
		}
	}
	if !found {
		writeErr(w, "provide either 'profile_name' or an inline 'profile'", http.StatusBadRequest)
		return
	}
	if profile.Kind == "" {
		profile.Kind = "mysql"
	}

	drv, err := registry.Get(profile.Kind, profile)
	if err != nil {
		writeErr(w, "connection failed: "+err.Error(), http.StatusBadGateway)
		return
	}

	sid := newSID()
	s.mu.Lock()
	s.sessions[sid] = &session{drv: drv}
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"session":  sid,
		"kind":     profile.Kind,
		"database": profile.Database,
	})
}

func (s *Server) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	sid := r.PathValue("sid")
	s.dropSession(sid)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) dropSession(sid string) {
	s.mu.Lock()
	sess, ok := s.sessions[sid]
	if ok {
		delete(s.sessions, sid)
	}
	s.mu.Unlock()
	if ok {
		_ = sess.drv.Close()
	}
}

func (s *Server) resolve(sid string) (*session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[sid]
	return sess, ok
}

// ---------------------------------------------------------------------------
// schema browsing

func (s *Server) handleDatabases(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.resolve(r.PathValue("sid"))
	if !ok {
		writeErr(w, "session not found", http.StatusNotFound)
		return
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	dbs, err := sess.drv.Databases()
	if err != nil {
		writeErr(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "databases": dbs})
}

func (s *Server) handleTables(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.resolve(r.PathValue("sid"))
	if !ok {
		writeErr(w, "session not found", http.StatusNotFound)
		return
	}
	schema := r.URL.Query().Get("schema")
	sess.mu.Lock()
	defer sess.mu.Unlock()
	tables, err := sess.drv.Tables(schema)
	if err != nil {
		writeErr(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tables": tables})
}

func (s *Server) handleColumns(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.resolve(r.PathValue("sid"))
	if !ok {
		writeErr(w, "session not found", http.StatusNotFound)
		return
	}
	q := r.URL.Query()
	schema, table := q.Get("schema"), q.Get("table")
	sess.mu.Lock()
	defer sess.mu.Unlock()
	cols, err := sess.drv.Columns(schema, table)
	if err != nil {
		writeErr(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "columns": cols})
}

// ---------------------------------------------------------------------------
// query & export

type queryRequest struct {
	SQL      string `json:"sql"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	Readonly bool   `json:"readonly"`
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.resolve(r.PathValue("sid"))
	if !ok {
		writeErr(w, "session not found", http.StatusNotFound)
		return
	}
	var req queryRequest
	if !readBody(w, r, &req) {
		return
	}
	if req.Readonly == false {
		req.Readonly = true // hard default: this console stays read-only
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()
	result, err := sess.drv.Query(req.SQL, req.Page, req.PageSize, req.Readonly)
	if err != nil {
		writeErr(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": result})
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.resolve(r.PathValue("sid"))
	if !ok {
		writeErr(w, "session not found", http.StatusNotFound)
		return
	}
	sqlText := r.URL.Query().Get("sql")

	sess.mu.Lock()
	defer sess.mu.Unlock()
	result, err := sess.drv.Query(sqlText, 1, 500, true)
	if err != nil {
		writeErr(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="export.csv"`)
	// BOM so Excel opens UTF-8 correctly.
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF})

	cw := csv.NewWriter(w)
	_ = cw.Write(result.Columns)
	for _, row := range result.Rows {
		record := make([]string, len(result.Columns))
		for i, col := range result.Columns {
			record[i] = fmt.Sprintf("%v", row[col])
		}
		_ = cw.Write(record)
	}
	cw.Flush()
}

// ---------------------------------------------------------------------------
// static frontend

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" {
		path = "index.html"
	} else {
		path = path[1:]
	}
	data, err := fs.ReadFile(s.staticFS, path)
	if err != nil {
		writeErr(w, "frontend missing: "+path, http.StatusNotFound)
		return
	}
	ctype := "application/octet-stream"
	switch {
	case hasExt(path, ".html"):
		ctype = "text/html; charset=utf-8"
	case hasExt(path, ".js"):
		ctype = "application/javascript; charset=utf-8"
	case hasExt(path, ".css"):
		ctype = "text/css; charset=utf-8"
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func hasExt(path, ext string) bool {
	if len(path) < len(ext) {
		return false
	}
	return path[len(path)-len(ext):] == ext
}

// newSID returns a random 32-hex session id.
func newSID() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("%x", buf)
}
