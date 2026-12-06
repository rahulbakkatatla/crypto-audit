// Package server hosts the ingest/query API for submitted crypto-BOMs.
//
//	POST /v1/scans        submit a crypto-bom.json report -> {id}
//	GET  /v1/scans/{id}   fetch a stored report
//	GET  /v1/scans        list stored scan ids
//	GET  /healthz         liveness
package server

import (
	"encoding/json"
	"net/http"

	"github.com/rahulbakkatatla/crypto-audit/internal/model"
	"github.com/rahulbakkatatla/crypto-audit/internal/store"
)

type API struct{ st store.Store }

func New(st store.Store) *API { return &API{st: st} }

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /v1/scans", a.createScan)
	mux.HandleFunc("GET /v1/scans/{id}", a.getScan)
	mux.HandleFunc("GET /v1/scans", a.listScans)
	return mux
}

func (a *API) createScan(w http.ResponseWriter, r *http.Request) {
	var rep model.Report
	if err := json.NewDecoder(r.Body).Decode(&rep); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid crypto-bom json: "+err.Error())
		return
	}
	if len(rep.Scans) == 0 {
		writeErr(w, http.StatusBadRequest, "report has no scans")
		return
	}
	id, err := a.st.Save(rep)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) getScan(w http.ResponseWriter, r *http.Request) {
	rep, err := a.st.Get(r.PathValue("id"))
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (a *API) listScans(w http.ResponseWriter, r *http.Request) {
	ids, err := a.st.List()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ids": ids})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
