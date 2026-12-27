package httpapi

import (
	"jazz-network-api/model"
	s "jazz-network-api/service"
	"net/http"
)

type ContactHandler struct {
	Service *s.ContactService
}

func (h *ContactHandler) Create(w http.ResponseWriter, r *http.Request) {
	input, err := decodeJSON[model.ContactInput](w, r)
	if err != nil {
		writeError(w, err)
		return
	}

	contact, err := h.Service.Create(r.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, contact)
}

func (h *ContactHandler) Update(w http.ResponseWriter, r *http.Request) {
	contactID, err := parsePathID(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}

	update, err := decodeJSON[model.ContactUpdate](w, r)
	if err != nil {
		writeError(w, err)
		return
	}

	contact, err := h.Service.Update(r.Context(), contactID, update)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, contact)
}

func (h *ContactHandler) Delete(w http.ResponseWriter, r *http.Request) {
	_, err := parseStrictQuery(r, deleteKeysQuery)
	if err != nil {
		writeError(w, err)
		return
	}

	organizerID, err := parsePathID(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.Service.Delete(r.Context(), organizerID); err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
