package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mercadosur/mercadosur-app/internal/domain"
	"github.com/mercadosur/mercadosur-app/internal/middleware"
	"github.com/mercadosur/mercadosur-app/internal/service"
	"github.com/rs/zerolog"
)

// AuthHandler maneja las peticiones de autenticación
type AuthHandler struct {
	userService service.UserService
	jwtSecret   string
	logger      *zerolog.Logger
}

func NewAuthHandler(userService service.UserService, jwtSecret string, logger *zerolog.Logger) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		jwtSecret:   jwtSecret,
		logger:      logger,
	}
}

// RegisterRequest representa la petición de registro
type RegisterRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Phone     string `json:"phone" validate:"required"`
	FirstName string `json:"first_name" validate:"required"`
	LastName  string `json:"last_name" validate:"required"`
	Password  string `json:"password" validate:"required,min=6"`
	Role      string `json:"role" validate:"required,oneof=buyer seller"`
}

// LoginRequest representa la petición de login
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// AuthResponse representa la respuesta de autenticación
type AuthResponse struct {
	User         domain.User `json:"user"`
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresAt    int64       `json:"expires_at"`
}

// Register maneja el registro de nuevos usuarios
// @Summary Registrar usuario
// @Description Registra un nuevo usuario en el sistema
// @Tags autenticación
// @Accept json
// @Produce json
// @Param register body RegisterRequest true "Datos de registro"
// @Success 201 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Crear usuario
	user := &domain.User{
		Email:     req.Email,
		Phone:     req.Phone,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      domain.UserRole(req.Role),
	}

	if err := h.userService.CreateUser(r.Context(), user); err != nil {
		if err.Error() == "email already exists" {
			h.writeError(w, http.StatusConflict, "Email already exists")
			return
		}
		h.logger.Error().Err(err).Msg("Failed to create user")
		h.writeError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	// Generar tokens
	accessToken, refreshToken, expiresAt, err := h.generateTokens(user)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to generate tokens")
		h.writeError(w, http.StatusInternalServerError, "Failed to generate tokens")
		return
	}

	response := AuthResponse{
		User:         *user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
	}

	h.writeJSON(w, http.StatusCreated, response)
}

// Login maneja el inicio de sesión
// @Summary Iniciar sesión
// @Description Inicia sesión con email y contraseña
// @Tags autenticación
// @Accept json
// @Produce json
// @Param login body LoginRequest true "Credenciales de login"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Buscar usuario por email
	user, err := h.userService.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "Invalid credentials")
		return
	}

	// TODO: Implementar verificación de contraseña con bcrypt
	// Por ahora, asumimos que la contraseña es válida

	// Generar tokens
	accessToken, refreshToken, expiresAt, err := h.generateTokens(user)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to generate tokens")
		h.writeError(w, http.StatusInternalServerError, "Failed to generate tokens")
		return
	}

	response := AuthResponse{
		User:         *user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    expiresAt,
	}

	h.writeJSON(w, http.StatusOK, response)
}

// RefreshToken maneja la actualización de tokens
// @Summary Refrescar token
// @Description Refresca el token de acceso usando el refresh token
// @Tags autenticación
// @Accept json
// @Produce json
// @Param refresh body RefreshTokenRequest true "Refresh token"
// @Success 200 {object} RefreshTokenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	// TODO: Implementar refresh token
	h.writeError(w, http.StatusNotImplemented, "Refresh token not implemented yet")
}

// Métodos auxiliares

func (h *AuthHandler) generateTokens(user *domain.User) (string, string, int64, error) {
	// Calcular tiempo de expiración
	expiresAt := time.Now().Add(24 * time.Hour).Unix()

	// Crear claims
	claims := &middleware.Claims{
		UserID: user.ID.String(),
		Email:  user.Email,
		Role:   string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Unix(expiresAt, 0)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	// Generar access token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := token.SignedString([]byte(h.jwtSecret))
	if err != nil {
		return "", "", 0, err
	}

	// TODO: Implementar refresh token real
	refreshToken := "refresh_token_placeholder"

	return accessToken, refreshToken, expiresAt, nil
}

func (h *AuthHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *AuthHandler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, ErrorResponse{
		Error:   message,
		Status:  status,
		Message: message,
	})
}