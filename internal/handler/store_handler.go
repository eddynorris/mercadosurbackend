package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mercadosur/mercadosur-app/internal/domain"
	"github.com/mercadosur/mercadosur-app/internal/service"
	"github.com/rs/zerolog"
)

// StoreHandler maneja las peticiones HTTP relacionadas con tiendas
type StoreHandler struct {
	storeService service.StoreService
	logger       *zerolog.Logger
}

func NewStoreHandler(storeService service.StoreService, logger *zerolog.Logger) *StoreHandler {
	return &StoreHandler{
		storeService: storeService,
		logger:       logger,
	}
}

// CreateStore crea una nueva tienda
// @Summary Crear tienda
// @Description Crea una nueva tienda en el sistema
// @Tags tiendas
// @Accept json
// @Produce json
// @Param store body domain.Store true "Datos de la tienda"
// @Success 201 {object} domain.Store
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /stores [post]
func (h *StoreHandler) CreateStore(w http.ResponseWriter, r *http.Request) {
	var store domain.Store
	if err := json.NewDecoder(r.Body).Decode(&store); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.storeService.CreateStore(r.Context(), &store); err != nil {
		h.logger.Error().Err(err).Msg("Failed to create store")
		h.writeError(w, http.StatusInternalServerError, "Failed to create store")
		return
	}

	h.writeJSON(w, http.StatusCreated, store)
}

// GetStore obtiene una tienda por ID
// @Summary Obtener tienda
// @Description Obtiene los datos de una tienda por su ID
// @Tags tiendas
// @Produce json
// @Param id path string true "ID de la tienda"
// @Success 200 {object} domain.Store
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /stores/{id} [get]
func (h *StoreHandler) GetStore(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "Store ID is required")
		return
	}

	store, err := h.storeService.GetStoreByID(r.Context(), id)
	if err != nil {
		h.writeError(w, http.StatusNotFound, "Store not found")
		return
	}

	h.writeJSON(w, http.StatusOK, store)
}

// UpdateStore actualiza una tienda
// @Summary Actualizar tienda
// @Description Actualiza los datos de una tienda
// @Tags tiendas
// @Accept json
// @Produce json
// @Param id path string true "ID de la tienda"
// @Param store body domain.Store true "Datos actualizados de la tienda"
// @Success 200 {object} domain.Store
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /stores/{id} [put]
func (h *StoreHandler) UpdateStore(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "Store ID is required")
		return
	}

	var store domain.Store
	if err := json.NewDecoder(r.Body).Decode(&store); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	storeID, err := uuid.Parse(id)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid store ID format")
		return
	}
	store.ID = storeID

	if err := h.storeService.UpdateStore(r.Context(), &store); err != nil {
		if err.Error() == "store not found" {
			h.writeError(w, http.StatusNotFound, "Store not found")
			return
		}
		h.logger.Error().Err(err).Msg("Failed to update store")
		h.writeError(w, http.StatusInternalServerError, "Failed to update store")
		return
	}

	h.writeJSON(w, http.StatusOK, store)
}

// DeleteStore elimina una tienda
// @Summary Eliminar tienda
// @Description Elimina una tienda del sistema
// @Tags tiendas
// @Param id path string true "ID de la tienda"
// @Success 204 "No Content"
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /stores/{id} [delete]
func (h *StoreHandler) DeleteStore(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "Store ID is required")
		return
	}

	if err := h.storeService.DeleteStore(r.Context(), id); err != nil {
		if err.Error() == "store not found" {
			h.writeError(w, http.StatusNotFound, "Store not found")
			return
		}
		h.logger.Error().Err(err).Msg("Failed to delete store")
		h.writeError(w, http.StatusInternalServerError, "Failed to delete store")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListStores lista tiendas con filtros y paginación
// @Summary Listar tiendas
// @Description Obtiene una lista paginada de tiendas con filtros opcionales
// @Tags tiendas
// @Produce json
// @Param limit query int false "Límite de resultados" default(20)
// @Param offset query int false "Desplazamiento" default(0)
// @Param is_verified query bool false "Filtrar por verificación"
// @Param status query string false "Filtrar por estado de verificación"
// @Param search query string false "Búsqueda por nombre o descripción"
// @Success 200 {array} domain.Store
// @Failure 500 {object} ErrorResponse
// @Router /stores [get]
func (h *StoreHandler) ListStores(w http.ResponseWriter, r *http.Request) {
	limit := getQueryInt(r, "limit", 20)
	offset := getQueryInt(r, "offset", 0)

	// Construir filtros
	var filters domain.StoreFilters
	
	if isVerified := r.URL.Query().Get("is_verified"); isVerified != "" {
		verified := isVerified == "true"
		filters.IsVerified = &verified
	}

	if status := r.URL.Query().Get("status"); status != "" {
		storeStatus := domain.StoreVerificationStatus(status)
		filters.Status = &storeStatus
	}

	if search := r.URL.Query().Get("search"); search != "" {
		filters.Search = &search
	}

	stores, err := h.storeService.ListStores(r.Context(), filters, limit, offset)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to list stores")
		h.writeError(w, http.StatusInternalServerError, "Failed to list stores")
		return
	}

	h.writeJSON(w, http.StatusOK, stores)
}

// Helper functions

func (h *StoreHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *StoreHandler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, ErrorResponse{
		Error:   message,
		Status:  status,
		Message: message,
	})
}