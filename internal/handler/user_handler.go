package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mercadosur/mercadosur-app/internal/domain"
	"github.com/mercadosur/mercadosur-app/internal/service"
	"github.com/rs/zerolog"
)

// UserHandler maneja las peticiones HTTP relacionadas con usuarios
type UserHandler struct {
	userService service.UserService
	logger      *zerolog.Logger
}

func NewUserHandler(userService service.UserService, logger *zerolog.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}

// CreateUser crea un nuevo usuario
// @Summary Crear usuario
// @Description Crea un nuevo usuario en el sistema
// @Tags usuarios
// @Accept json
// @Produce json
// @Param user body domain.User true "Datos del usuario"
// @Success 201 {object} domain.User
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user domain.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.userService.CreateUser(r.Context(), &user); err != nil {
		if err.Error() == "email already exists" {
			h.writeError(w, http.StatusConflict, "Email already exists")
			return
		}
		h.logger.Error().Err(err).Msg("Failed to create user")
		h.writeError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	h.writeJSON(w, http.StatusCreated, user)
}

// GetUser obtiene un usuario por ID
// @Summary Obtener usuario
// @Description Obtiene los datos de un usuario por su ID
// @Tags usuarios
// @Produce json
// @Param id path string true "ID del usuario"
// @Success 200 {object} domain.User
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	user, err := h.userService.GetUserByID(r.Context(), id)
	if err != nil {
		h.writeError(w, http.StatusNotFound, "User not found")
		return
	}

	h.writeJSON(w, http.StatusOK, user)
}

// UpdateUser actualiza un usuario
// @Summary Actualizar usuario
// @Description Actualiza los datos de un usuario
// @Tags usuarios
// @Accept json
// @Produce json
// @Param id path string true "ID del usuario"
// @Param user body domain.User true "Datos actualizados del usuario"
// @Success 200 {object} domain.User
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	var user domain.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Establecer el ID del usuario
	userID, err := uuid.Parse(id)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid user ID format")
		return
	}
	user.ID = userID

	if err := h.userService.UpdateUser(r.Context(), &user); err != nil {
		if err.Error() == "user not found" {
			h.writeError(w, http.StatusNotFound, "User not found")
			return
		}
		h.logger.Error().Err(err).Msg("Failed to update user")
		h.writeError(w, http.StatusInternalServerError, "Failed to update user")
		return
	}

	h.writeJSON(w, http.StatusOK, user)
}

// DeleteUser elimina un usuario
// @Summary Eliminar usuario
// @Description Elimina un usuario del sistema
// @Tags usuarios
// @Param id path string true "ID del usuario"
// @Success 204 "No Content"
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	if err := h.userService.DeleteUser(r.Context(), id); err != nil {
		if err.Error() == "user not found" {
			h.writeError(w, http.StatusNotFound, "User not found")
			return
		}
		h.logger.Error().Err(err).Msg("Failed to delete user")
		h.writeError(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListUsers lista usuarios con paginación
// @Summary Listar usuarios
// @Description Obtiene una lista paginada de usuarios
// @Tags usuarios
// @Produce json
// @Param limit query int false "Límite de resultados" default(20)
// @Param offset query int false "Desplazamiento" default(0)
// @Success 200 {array} domain.User
// @Failure 500 {object} ErrorResponse
// @Router /users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	limit := getQueryInt(r, "limit", 20)
	offset := getQueryInt(r, "offset", 0)

	users, err := h.userService.ListUsers(r.Context(), limit, offset)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to list users")
		h.writeError(w, http.StatusInternalServerError, "Failed to list users")
		return
	}

	h.writeJSON(w, http.StatusOK, users)
}

// Helper functions

func (h *UserHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *UserHandler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, ErrorResponse{
		Error:   message,
		Status:  status,
		Message: message,
	})
}

// ErrorResponse representa una respuesta de error
type ErrorResponse struct {
	Error   string `json:"error"`
	Status  int    `json:"status"`
	Message string `json:"message"`
}

func getQueryInt(r *http.Request, key string, defaultValue int) int {
	if value := r.URL.Query().Get(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil && intValue > 0 {
			return intValue
		}
	}
	return defaultValue
}