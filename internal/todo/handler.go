package todo

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type Handler struct {
	store *Store
}

func NewHandler(store *Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) Routes() *http.ServeMux {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", h.List)
	mux.HandleFunc("POST /todos", h.Create)
	mux.HandleFunc("GET /todos/{id}", h.Get)
	mux.HandleFunc("DELETE /todos/{id}", h.Delete)
	mux.HandleFunc("PUT /todos/{id}", h.Update)
	return mux
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {

	todos := h.store.List()
	writeJSON(w, http.StatusOK, todos)
}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {

		w.WriteHeader(http.StatusBadRequest)
		return
	}

	todo, err := h.store.Get(id)

	if errors.Is(err, ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, todo)
}
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {

	var input struct {
		Title string `json:"title"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if input.Title == "" {

		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}
	novo := h.store.Create(input.Title)

	writeJSON(w, http.StatusCreated, novo)

}
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var input struct {
		Title string `json:"title"`
		Done  bool   `json:"done"`
	}

	if err = json.NewDecoder(r.Body).Decode(&input); err != nil {

		w.WriteHeader(http.StatusBadRequest)
		return
	}

	todo, err := h.store.Update(id, input.Title, input.Done)

	if errors.Is(err, ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, todo)

}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = h.store.Delete(id)
	if errors.Is(err, ErrNotFound) {

		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, data any) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
