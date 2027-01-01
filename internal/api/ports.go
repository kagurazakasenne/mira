package api

import (
	"net/http"
	"strconv"
	"strings"

	"mira/internal/model"
)

// SetPortHooks wires the HTTP listener switch and the discovery announcer.
// rebind is nil when Mira is not directly reachable on its public port (for
// example inside Docker behind a 8686:8080 port mapping); in that case only
// the port advertised to clients changes, the listener stays where it is.
func (s *Server) SetPortHooks(rebind func(port int) error, onPort func(port int)) {
	s.portMu.Lock()
	defer s.portMu.Unlock()
	s.rebind = rebind
	s.onPort = onPort
}

// PublicPort is the port browsers and the Android app should use.
func (s *Server) PublicPort() int {
	s.portMu.Lock()
	defer s.portMu.Unlock()
	return s.publicPort
}

// defaultPublicPort is the port announced when the setting is not overridden.
func (s *Server) defaultPublicPort() int {
	if p, err := strconv.Atoi(strings.TrimSpace(s.cfg.DiscoveryHTTPPort)); err == nil && p >= 1 && p <= 65535 {
		return p
	}
	return s.listenPort
}

// settingsView fills in the effective port and how the server is exposed.
// Must be called with portMu held.
func (s *Server) settingsView(st model.Settings) model.Settings {
	st.Port = s.publicPort
	st.ListenPort = s.listenPort
	direct := s.listenPort == s.publicPort
	st.Direct = &direct
	st.Rebound = nil
	return st
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.settingsView(s.store.Settings()))
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var req model.Settings
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求格式不正确")
		return
	}

	s.portMu.Lock()
	defer s.portMu.Unlock()

	oldPublic, oldListen := s.publicPort, s.listenPort
	oldSaved := s.store.Settings()

	newPublic := req.Port
	if newPublic == 0 {
		newPublic = oldPublic // field omitted: keep the current port
	}
	if newPublic < 1 || newPublic > 65535 {
		writeError(w, http.StatusBadRequest, "端口号需在 1–65535 之间")
		return
	}

	// Persist an override only when it differs from the default port, so
	// changing MIRA_DISCOVERY_HTTP_PORT later still works for untouched setups.
	saved := req
	saved.Port = 0
	if newPublic != s.defaultPublicPort() {
		saved.Port = newPublic
	}
	updated, err := s.mgr.UpdateSettings(saved)
	if err != nil {
		s.fail(w, err)
		return
	}

	rebound := false
	if newPublic != oldPublic {
		if oldListen == oldPublic && s.rebind != nil {
			if err := s.rebind(newPublic); err != nil {
				// Roll back so the saved port and the live listener never disagree.
				_, _ = s.mgr.UpdateSettings(oldSaved)
				writeError(w, http.StatusConflict, "端口 "+strconv.Itoa(newPublic)+" 无法使用，可能已被占用或没有权限")
				return
			}
			s.listenPort = newPublic
			rebound = true
		}
		s.publicPort = newPublic
		if s.onPort != nil {
			s.onPort(newPublic)
		}
	}

	view := s.settingsView(updated)
	view.Rebound = &rebound
	writeJSON(w, http.StatusOK, view)
}
