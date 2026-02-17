package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"gymtracking/internal/db/pg"
	"gymtracking/internal/middleware"
	"gymtracking/internal/models"
)

// Handler структура обработчиков
type Handler struct {
	repo pg.Repository
}

// NewHandler создает новый обработчик
func NewHandler(repo pg.Repository) *Handler {
	return &Handler{repo: repo}
}

// Response структура единого ответа API
type Response struct {
	Data  interface{} `json:"data"`
	Error string      `json:"error"`
}

// respondWithJSON отправляет JSON-ответ в едином формате
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(Response{Data: payload, Error: ""})
}

// respondWithError отправляет ошибку в едином формате
func respondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(Response{Data: nil, Error: message})
}

// --- Profile ---

// GetProfile возвращает профиль пользователя
// GET /api/profile
func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "User not found in context")
		return
	}

	stats, err := h.repo.GetUserStatistics(user.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get user statistics")
		return
	}

	respondWithJSON(w, http.StatusOK, stats)
}

// --- Workouts ---

// GetWorkout возвращает тренировку за дату
// GET /api/workouts/{date}
func (h *Handler) GetWorkout(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "User not found in context")
		return
	}

	date := chi.URLParam(r, "date")
	if date == "" {
		respondWithError(w, http.StatusBadRequest, "Date is required")
		return
	}

	// Проверяем формат даты
	if _, err := time.Parse("2006-01-02", date); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid date format, expected YYYY-MM-DD")
		return
	}

	// Получаем или создаем тренировку
	workout, err := h.repo.GetOrCreateWorkout(user.ID, date)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get workout")
		return
	}

	// Получаем упражнения тренировки
	exercises, err := h.repo.GetWorkoutExercises(workout.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get exercises")
		return
	}

	// Получаем длительность тренировки
	duration, err := h.repo.GetWorkoutDuration(workout.ID)
	if err != nil {
		duration = 0
	}

	response := models.WorkoutResponse{
		WorkoutID:       workout.ID,
		Date:            workout.WorkoutDate,
		Exercises:       exercises,
		DurationMinutes: duration,
	}

	respondWithJSON(w, http.StatusOK, response)
}

// --- Exercises ---

// GetExerciseSuggestions возвращает подсказки для автодополнения
// GET /api/exercises/suggestions?q={query}&limit={limit}
func (h *Handler) GetExerciseSuggestions(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "User not found in context")
		return
	}

	query := r.URL.Query().Get("q")
	limitStr := r.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	suggestions, err := h.repo.GetSuggestions(user.ID, query, limit)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get suggestions")
		return
	}

	respondWithJSON(w, http.StatusOK, models.SuggestionsResponse{Suggestions: suggestions})
}

// CreateExercise создает новое упражнение
// POST /api/exercises
func (h *Handler) CreateExercise(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "User not found in context")
		return
	}

	var req models.CreateExerciseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "Exercise name is required")
		return
	}

	exercise, err := h.repo.CreateExercise(user.ID, req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create exercise")
		return
	}

	respondWithJSON(w, http.StatusCreated, exercise)
}

// --- Sets ---

// GetExerciseSets возвращает сеты упражнения в тренировке
// GET /api/workouts/{date}/exercises/{exercise_id}/sets
func (h *Handler) GetExerciseSets(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "User not found in context")
		return
	}

	date := chi.URLParam(r, "date")
	exerciseIDStr := chi.URLParam(r, "exercise_id")

	if date == "" || exerciseIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Date and exercise_id are required")
		return
	}

	exerciseID, err := strconv.Atoi(exerciseIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exercise_id")
		return
	}

	// Получаем тренировку
	workout, err := h.repo.GetOrCreateWorkout(user.ID, date)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get workout")
		return
	}

	// Получаем информацию об упражнении
	exercise, err := h.repo.GetExerciseByID(exerciseID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Exercise not found")
		return
	}

	// Получаем сеты
	sets, err := h.repo.GetSetsByWorkoutAndExercise(workout.ID, exerciseID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get sets")
		return
	}

	// Конвертируем в ответ
	setResponses := make([]models.SetResponse, len(sets))
	for i, s := range sets {
		setResponses[i] = models.SetResponse{
			SetID:     s.ID,
			Weight:    s.Weight,
			Reps:      s.Reps,
			Timestamp: s.Timestamp.Format(time.RFC3339),
			OneRM:     models.CalculateOneRM(s.Weight, s.Reps),
		}
	}

	// Получаем личный рекорд
	pr, _ := h.repo.GetPersonalRecord(exerciseID)

	response := models.ExerciseSetsResponse{
		ExerciseID:     exercise.ID,
		ExerciseName:   exercise.Name,
		Sets:           setResponses,
		PersonalRecord: pr,
	}

	respondWithJSON(w, http.StatusOK, response)
}

// CreateSet создает новый сет
// POST /api/workouts/{date}/exercises/{exercise_id}/sets
func (h *Handler) CreateSet(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "User not found in context")
		return
	}

	date := chi.URLParam(r, "date")
	exerciseIDStr := chi.URLParam(r, "exercise_id")

	if date == "" || exerciseIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Date and exercise_id are required")
		return
	}

	exerciseID, err := strconv.Atoi(exerciseIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exercise_id")
		return
	}

	var req models.CreateSetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Weight <= 0 {
		respondWithError(w, http.StatusBadRequest, "Weight must be greater than 0")
		return
	}

	if req.Reps <= 0 || req.Reps > 100 {
		respondWithError(w, http.StatusBadRequest, "Reps must be between 1 and 100")
		return
	}

	// Получаем или создаем тренировку
	workout, err := h.repo.GetOrCreateWorkout(user.ID, date)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get workout")
		return
	}

	// Проверяем существование упражнения
	_, err = h.repo.GetExerciseByID(exerciseID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Exercise not found")
		return
	}

	// Создаем сет
	set, err := h.repo.CreateSet(workout.ID, exerciseID, req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create set")
		return
	}

	// Рассчитываем время отдыха (по умолчанию 120 секунд)
	restTimerSeconds := 120

	response := models.CreateSetResponse{
		SetID:            set.ID,
		Weight:           set.Weight,
		Reps:             set.Reps,
		Timestamp:        set.Timestamp.Format(time.RFC3339),
		OneRM:            models.CalculateOneRM(set.Weight, set.Reps),
		RestTimerSeconds: restTimerSeconds,
	}

	respondWithJSON(w, http.StatusCreated, response)
}

// --- Statistics ---

// GetExerciseStatistics возвращает статистику упражнения
// GET /api/exercises/{exercise_id}/statistics?period={period}
func (h *Handler) GetExerciseStatistics(w http.ResponseWriter, r *http.Request) {
	_, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "User not found in context")
		return
	}

	exerciseIDStr := chi.URLParam(r, "exercise_id")
	if exerciseIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "Exercise ID is required")
		return
	}

	exerciseID, err := strconv.Atoi(exerciseIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid exercise ID")
		return
	}

	period := r.URL.Query().Get("period")
	if period == "" {
		period = "30d"
	}

	// Проверяем период
	validPeriods := map[string]bool{"7d": true, "30d": true, "90d": true, "1y": true, "all": true}
	if !validPeriods[period] {
		respondWithError(w, http.StatusBadRequest, "Invalid period. Allowed: 7d, 30d, 90d, 1y, all")
		return
	}

	stats, err := h.repo.GetExerciseStatistics(exerciseID, period)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get exercise statistics")
		return
	}

	respondWithJSON(w, http.StatusOK, stats)
}
