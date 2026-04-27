package rest

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"network_hw/backend/storage"
	pb "network_hw/proto"
)

type RestHandler struct {
	store *storage.ShardedStorage
}

func NewRestHandler(store *storage.ShardedStorage) *RestHandler {
	return &RestHandler{store: store}
}

func (h *RestHandler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/notes", h.AddNote).Methods("POST")
	r.HandleFunc("/notes", h.ListNotes).Methods("GET")
	r.HandleFunc("/notes/{id}", h.GetNote).Methods("GET")
	r.HandleFunc("/notes/{id}", h.UpdateNote).Methods("PUT")
	r.HandleFunc("/notes/{id}", h.DeleteNote).Methods("DELETE")
}

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func (h *RestHandler) AddNote(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	note, err := h.store.AddNote(req.Title, req.Description)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, note)
}

func (h *RestHandler) ListNotes(w http.ResponseWriter, r *http.Request) {
	notes, err := h.store.ListNotes()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if notes == nil {
		notes = make([]*pb.Note, 0)
	}
	respondJSON(w, http.StatusOK, notes)
}

func (h *RestHandler) GetNote(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	note, err := h.store.GetNote(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Note not found")
		return
	}
	respondJSON(w, http.StatusOK, note)
}

func (h *RestHandler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req struct {
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	note, err := h.store.UpdateNote(id, req.Description)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, note)
}

func (h *RestHandler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	err := h.store.DeleteNote(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}
