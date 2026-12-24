package httpapi

import (
	"jazz-network-api/model"
	"jazz-network-api/service"
	"net/http"
)

type EmailTemplateHandler struct {
	Service *service.EmailTemplateService
}

func (h *EmailTemplateHandler) Create(w http.ResponseWriter, r *http.Request) {
	input, err := decodeJSON[model.EmailTemplateInput](w, r)
	if err != nil {
		writeError(w, err)
		return
	}

	tpl, err := h.Service.Create(r.Context(), input)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, tpl)
}

func (h *EmailTemplateHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parsePathID(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}

	tpl, err := h.Service.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, tpl)
}

func (h *EmailTemplateHandler) List(w http.ResponseWriter, r *http.Request) {
	tpls, err := h.Service.List(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, tpls)
}

func (h *EmailTemplateHandler) Update(w http.ResponseWriter, r *http.Request) {
	tplID, err := parsePathID(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}

	update, err := decodeJSON[model.EmailTemplateUpdate](w, r)
	if err != nil {
		writeError(w, err)
		return
	}

	tpl, err := h.Service.Update(r.Context(), tplID, update)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, tpl)
}

func (h *EmailTemplateHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tplID, err := parsePathID(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}

	if err := h.Service.Delete(r.Context(), tplID); err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
