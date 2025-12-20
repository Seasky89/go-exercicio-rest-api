package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Seasky89/go-rest-api/internal/model"
	"github.com/Seasky89/go-rest-api/internal/service"
	"github.com/gorilla/mux"
)

type PersonalidadeHandler struct {
	service *service.PersonalidadeService
}

func NewPersonalidadeHandler(service *service.PersonalidadeService) *PersonalidadeHandler {
	return &PersonalidadeHandler{service: service}
}

func (h *PersonalidadeHandler) Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Home Page")
}

func (h *PersonalidadeHandler) Listar(w http.ResponseWriter, r *http.Request) {
	p, err := h.service.Listar()
	if err != nil {
		handleError(w, err)
		return
	}
	json.NewEncoder(w).Encode(p)
}

func (h *PersonalidadeHandler) BuscarPorID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	p, err := h.service.BuscarPorID(id)
	if err != nil {
		handleError(w, err)
		return
	}
	json.NewEncoder(w).Encode(p)
}

func (h *PersonalidadeHandler) Criar(w http.ResponseWriter, r *http.Request) {
	var data model.Personalidade
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "json inválido", http.StatusBadRequest)
		return
	}

	p, err := h.service.Criar(data)
	if err != nil {
		handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

func (h *PersonalidadeHandler) Deletar(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	p, err := h.service.Deletar(id)
	if err != nil {
		handleError(w, err)
		return
	}
	json.NewEncoder(w).Encode(p)
}

func (h *PersonalidadeHandler) Atualizar(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	var data model.Personalidade
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "json inválido", http.StatusBadRequest)
		return
	}

	p, err := h.service.Atualizar(id, data)
	if err != nil {
		handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(p)
}

func handleError(w http.ResponseWriter, err error) {
	switch err {
	case service.ErrNotFound:
		http.Error(w, err.Error(), http.StatusNotFound)
	case service.ErrNomeObrigatorio, service.ErrHistoriaCurta:
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, "erro interno", http.StatusInternalServerError)
	}
}
