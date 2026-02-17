package models

import (
	"time"
)

// User представляет пользователя Telegram
type User struct {
	ID         int       `json:"id" db:"id"`
	TelegramID int64     `json:"telegram_id" db:"telegram_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// Workout представляет тренировку за конкретную дату
type Workout struct {
	ID          int       `json:"id" db:"id"`
	UserID      int       `json:"user_id" db:"user_id"`
	WorkoutDate string    `json:"workout_date" db:"workout_date"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// Exercise представляет упражнение пользователя
type Exercise struct {
	ID          int       `json:"id" db:"id"`
	UserID      int       `json:"user_id" db:"user_id"`
	Name        string    `json:"name" db:"name"`
	MuscleGroup *string   `json:"muscle_group,omitempty" db:"muscle_group"`
	Equipment   *string   `json:"equipment,omitempty" db:"equipment"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// Set представляет один подход (сет) в тренировке
type Set struct {
	ID         int       `json:"id" db:"id"`
	WorkoutID  int       `json:"workout_id" db:"workout_id"`
	ExerciseID int       `json:"exercise_id" db:"exercise_id"`
	Weight     float64   `json:"weight" db:"weight"`
	Reps       int       `json:"reps" db:"reps"`
	Timestamp  time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// ExerciseSuggestion представляет подсказку для автодополнения
type ExerciseSuggestion struct {
	UserID     int       `json:"-" db:"user_id"`
	Name       string    `json:"name" db:"exercise_name"`
	LastUsed   time.Time `json:"last_used" db:"last_used"`
	UsageCount int       `json:"usage_count" db:"usage_count"`
}

// --- Request/Response models ---

// CreateExerciseRequest запрос на создание упражнения
type CreateExerciseRequest struct {
	Name        string `json:"name"`
	MuscleGroup string `json:"muscle_group,omitempty"`
	Equipment   string `json:"equipment,omitempty"`
}

// CreateSetRequest запрос на создание сета
type CreateSetRequest struct {
	Weight float64 `json:"weight"`
	Reps   int     `json:"reps"`
}

// --- Response models ---

// ProfileResponse ответ профиля пользователя
type ProfileResponse struct {
	UserID            int     `json:"user_id"`
	TelegramID        int64   `json:"telegram_id"`
	TotalWorkouts     int     `json:"total_workouts"`
	TotalSets         int     `json:"total_sets"`
	TotalWeightLifted float64 `json:"total_weight_lifted"`
	FavoriteExercise  *string `json:"favorite_exercise,omitempty"`
	CreatedAt         string  `json:"created_at"`
}

// WorkoutExercise упражнение в тренировке
type WorkoutExercise struct {
	ExerciseID  int     `json:"exercise_id"`
	Name        string  `json:"name"`
	MuscleGroup *string `json:"muscle_group,omitempty"`
	Equipment   *string `json:"equipment,omitempty"`
	SetsCount   int     `json:"sets_count"`
	TotalVolume float64 `json:"total_volume"`
}

// WorkoutResponse ответ тренировки
type WorkoutResponse struct {
	WorkoutID       int               `json:"workout_id"`
	Date            string            `json:"date"`
	Exercises       []WorkoutExercise `json:"exercises"`
	DurationMinutes int               `json:"duration_minutes"`
}

// SetResponse сет с рассчитанным 1RM
type SetResponse struct {
	SetID     int     `json:"set_id"`
	Weight    float64 `json:"weight"`
	Reps      int     `json:"reps"`
	Timestamp string  `json:"timestamp"`
	OneRM     float64 `json:"one_rm"`
}

// PersonalRecord личный рекорд
type PersonalRecord struct {
	Weight float64 `json:"weight"`
	Reps   int     `json:"reps"`
	OneRM  float64 `json:"one_rm"`
	Date   string  `json:"date"`
}

// ExerciseSetsResponse ответ с историей сетов
type ExerciseSetsResponse struct {
	ExerciseID     int             `json:"exercise_id"`
	ExerciseName   string          `json:"exercise_name"`
	Sets           []SetResponse   `json:"sets"`
	PersonalRecord *PersonalRecord `json:"personal_record,omitempty"`
}

// CreateSetResponse ответ после создания сета
type CreateSetResponse struct {
	SetID            int     `json:"set_id"`
	Weight           float64 `json:"weight"`
	Reps             int     `json:"reps"`
	Timestamp        string  `json:"timestamp"`
	OneRM            float64 `json:"one_rm"`
	RestTimerSeconds int     `json:"rest_timer_seconds"`
}

// ChartDataPoint точка данных для графика
type ChartDataPoint struct {
	Date      string  `json:"date"`
	MaxWeight float64 `json:"max_weight"`
	MaxOneRM  float64 `json:"max_one_rm"`
}

// Records структура рекордов
type Records struct {
	MaxWeight *RecordValue `json:"max_weight,omitempty"`
	MaxReps   *RecordValue `json:"max_reps,omitempty"`
	MaxOneRM  *RecordValue `json:"max_one_rm,omitempty"`
	MaxVolume *RecordValue `json:"max_volume,omitempty"`
}

// RecordValue значение рекорда
type RecordValue struct {
	Value float64 `json:"value"`
	Date  string  `json:"date"`
}

// ExerciseStatisticsResponse статистика упражнения
type ExerciseStatisticsResponse struct {
	ExerciseID   int              `json:"exercise_id"`
	ExerciseName string           `json:"exercise_name"`
	Period       string           `json:"period"`
	Records      Records          `json:"records"`
	ChartData    []ChartDataPoint `json:"chart_data"`
}

// SuggestionsResponse ответ с подсказками
type SuggestionsResponse struct {
	Suggestions []ExerciseSuggestion `json:"suggestions"`
}

// ErrorResponse ответ с ошибкой
type ErrorResponse struct {
	Error string `json:"error"`
}

// CalculateOneRM рассчитывает 1RM по формуле Брзинского
// 1RM = вес × (36 / (37 − повторения))
// Применяется только для 1-10 повторений
func CalculateOneRM(weight float64, reps int) float64 {
	if reps < 1 || reps > 10 {
		return weight
	}
	return weight * (36.0 / (37.0 - float64(reps)))
}
