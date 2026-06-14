package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jskonst/ai-teacher-backend/internal/model"
	"github.com/jskonst/ai-teacher-backend/internal/repository"
	"github.com/jskonst/ai-teacher-backend/internal/service"
)

type Handler struct {
	repo     repository.Repository
	openmaic *service.OpenMAICClient
	limiter  *service.RateLimiter
}

func NewHandler(repo repository.Repository, openmaic *service.OpenMAICClient, limiter *service.RateLimiter) *Handler {
	return &Handler{
		repo:     repo,
		openmaic: openmaic,
		limiter:  limiter,
	}
}

type GenerateRequest struct {
	UserID   int64  `json:"user_id"`
	Topic    string `json:"topic"`
	PDFBase64 string `json:"pdf_base64,omitempty"`
}

func (h *Handler) GenerateCourse(w http.ResponseWriter, r *http.Request) {
	var req GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Topic == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "topic is required"})
		return
	}

	user, err := h.repo.GetUser(r.Context(), req.UserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get user"})
		return
	}
	if user == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}

	allowed, reason, err := h.limiter.Check(r.Context(), req.UserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "rate limit check failed"})
		return
	}
	if !allowed {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": reason})
		return
	}

	var pdfData []byte
	if req.PDFBase64 != "" {
		pdfData = []byte(req.PDFBase64)
	}

	result, err := h.openmaic.GenerateCourse(r.Context(), req.Topic, pdfData)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "failed to generate course"})
		return
	}

	_ = h.repo.LogUsage(r.Context(), &model.UsageLog{
		UserID:     req.UserID,
		Action:     "generate",
		TokensUsed: result.Tokens,
		Cost:       result.Cost,
		Endpoint:   "/api/generate",
		StatusCode: http.StatusOK,
	})

	writeJSON(w, http.StatusOK, result)
}

type UserResponse struct {
	ID             int64  `json:"id"`
	Role           string `json:"role"`
	PreferredModel string `json:"preferred_model"`
	DailyLimit     int    `json:"daily_limit"`
	RateLimitSec   int    `json:"rate_limit_sec"`
	CreatedAt      string `json:"created_at"`
	DailyCount     int    `json:"daily_count"`
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
		return
	}

	user, err := h.repo.GetUser(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get user"})
		return
	}
	if user == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}

	writeJSON(w, http.StatusOK, UserResponse{
		ID:             user.ID,
		Role:           string(user.Role),
		PreferredModel: user.PreferredModel,
		DailyLimit:     user.DailyLimit,
		RateLimitSec:   user.RateLimitSec,
		CreatedAt:      user.CreatedAt,
		DailyCount:     user.DailyCount,
	})
}

type CreateUserRequest struct {
	ID             int64  `json:"id"`
	Role           string `json:"role"`
	PreferredModel string `json:"preferred_model"`
	DailyLimit     int    `json:"daily_limit"`
	RateLimitSec   int    `json:"rate_limit_sec"`
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Role == "" {
		req.Role = "user"
	}
	if req.PreferredModel == "" {
		req.PreferredModel = "gemini-2.0-flash"
	}
	if req.DailyLimit == 0 {
		req.DailyLimit = 50
	}
	if req.RateLimitSec == 0 {
		req.RateLimitSec = 2
	}

	user := &model.User{
		ID:             req.ID,
		Role:           model.Role(req.Role),
		PreferredModel: req.PreferredModel,
		DailyLimit:     req.DailyLimit,
		RateLimitSec:   req.RateLimitSec,
	}

	if err := h.repo.CreateUser(r.Context(), user); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

type UpdateUserRequest struct {
	Role           string `json:"role"`
	PreferredModel string `json:"preferred_model"`
	DailyLimit     int    `json:"daily_limit"`
	RateLimitSec   int    `json:"rate_limit_sec"`
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid user id"})
		return
	}

	user, err := h.repo.GetUser(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get user"})
		return
	}
	if user == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Role != "" {
		user.Role = model.Role(req.Role)
	}
	if req.PreferredModel != "" {
		user.PreferredModel = req.PreferredModel
	}
	if req.DailyLimit != 0 {
		user.DailyLimit = req.DailyLimit
	}
	if req.RateLimitSec != 0 {
		user.RateLimitSec = req.RateLimitSec
	}

	if err := h.repo.UpdateUser(r.Context(), user); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update user"})
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.ListUsers(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list users"})
		return
	}

	var resp []UserResponse
	for _, u := range users {
		resp = append(resp, UserResponse{
			ID:             u.ID,
			Role:           string(u.Role),
			PreferredModel: u.PreferredModel,
			DailyLimit:     u.DailyLimit,
			RateLimitSec:   u.RateLimitSec,
			CreatedAt:      u.CreatedAt,
			DailyCount:     u.DailyCount,
		})
	}

	writeJSON(w, http.StatusOK, resp)
}

type StatsResponse struct {
	TotalUsers   int          `json:"total_users"`
	TodayTokens  int64        `json:"today_tokens"`
	TopUsers     []UserUsage  `json:"top_users"`
}

type UserUsage struct {
	UserID int64 `json:"user_id"`
	Tokens int64 `json:"tokens"`
}

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.ListUsers(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list users"})
		return
	}

	var totalTokens int64
	var topUsers []UserUsage

	for _, u := range users {
		tokens, err := h.repo.GetUserTodayTokens(r.Context(), u.ID)
		if err != nil {
			continue
		}
		totalTokens += tokens
		if tokens > 0 {
			topUsers = append(topUsers, UserUsage{UserID: u.ID, Tokens: tokens})
		}
	}

	writeJSON(w, http.StatusOK, StatsResponse{
		TotalUsers:  len(users),
		TodayTokens: totalTokens,
		TopUsers:    topUsers,
	})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
