package webapi

import (
	"net/http"

	"github.com/chrissnell/graywolf/pkg/aprs"
	"github.com/chrissnell/graywolf/pkg/configstore"
)

func (s *Server) registerReceiveFilters(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/preferences/receive-filters", func(w http.ResponseWriter, r *http.Request) {
		c, err := s.store.GetReceiveFilters(r.Context())
		if err != nil {
			s.internalError(w, r, "get receive filters", err)
			return
		}
		writeJSON(w, http.StatusOK, c)
	})
	mux.HandleFunc("PUT /api/preferences/receive-filters", func(w http.ResponseWriter, r *http.Request) {
		req, err := decodeJSON[struct {
			FilterDAPNET   *bool    `json:"filter_dapnet"`
			IgnoreStations *bool    `json:"ignore_stations"`
			Callsigns      []string `json:"callsigns"`
		}](r)
		if err != nil {
			badRequest(w, err.Error())
			return
		}
		if req.FilterDAPNET == nil || req.IgnoreStations == nil || req.Callsigns == nil {
			badRequest(w, "filter_dapnet, ignore_stations and callsigns are required")
			return
		}
		c, err := configstore.NormalizeReceiveFilters(aprs.ReceiveFilterConfig{FilterDAPNET: *req.FilterDAPNET, IgnoreStations: *req.IgnoreStations, Callsigns: req.Callsigns})
		if err != nil {
			badRequest(w, err.Error())
			return
		}
		if err := s.store.UpsertReceiveFilters(r.Context(), c); err != nil {
			s.internalError(w, r, "save receive filters", err)
			return
		}
		writeJSON(w, http.StatusOK, c)
	})
}
