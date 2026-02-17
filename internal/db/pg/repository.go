package pg

import (
	"database/sql"
	"fmt"
	"time"

	"gymtracking/internal/models"
)

// Repository интерфейс для работы с БД
type Repository interface {
	// Users
	GetOrCreateUser(telegramID int64) (*models.User, error)
	GetUserByID(id int) (*models.User, error)

	// Workouts
	GetOrCreateWorkout(userID int, date string) (*models.Workout, error)
	GetWorkoutByID(id int) (*models.Workout, error)
	GetWorkoutByUserAndDate(userID int, date string) (*models.Workout, error)

	// Exercises
	CreateExercise(userID int, req models.CreateExerciseRequest) (*models.Exercise, error)
	GetExerciseByID(id int) (*models.Exercise, error)
	GetExercisesByUser(userID int) ([]models.Exercise, error)
	GetExerciseByUserAndName(userID int, name string) (*models.Exercise, error)

	// Sets
	CreateSet(workoutID, exerciseID int, req models.CreateSetRequest) (*models.Set, error)
	GetSetsByWorkout(workoutID int) ([]models.Set, error)
	GetSetsByWorkoutAndExercise(workoutID, exerciseID int) ([]models.Set, error)
	GetSetsByExercise(exerciseID int) ([]models.Set, error)

	// Suggestions
	GetSuggestions(userID int, query string, limit int) ([]models.ExerciseSuggestion, error)
	UpdateSuggestion(userID int, exerciseName string) error

	// Statistics
	GetUserStatistics(userID int) (*models.ProfileResponse, error)
	GetWorkoutExercises(workoutID int) ([]models.WorkoutExercise, error)
	GetWorkoutDuration(workoutID int) (int, error)
	GetExerciseStatistics(exerciseID int, period string) (*models.ExerciseStatisticsResponse, error)
	GetPersonalRecord(exerciseID int) (*models.PersonalRecord, error)
}

// PostgresRepository реализация Repository для PostgreSQL
type PostgresRepository struct {
	db *sql.DB
}

// NewRepository создает новый репозиторий
func NewRepository(db *sql.DB) Repository {
	return &PostgresRepository{db: db}
}

// --- Users ---

func (r *PostgresRepository) GetOrCreateUser(telegramID int64) (*models.User, error) {
	// Пытаемся найти существующего пользователя
	user, err := r.getUserByTelegramID(telegramID)
	if err == nil {
		return user, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	// Создаем нового пользователя
	query := `INSERT INTO users (telegram_id) VALUES ($1) RETURNING id, telegram_id, created_at`
	user = &models.User{}
	err = r.db.QueryRow(query, telegramID).Scan(&user.ID, &user.TelegramID, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	return user, nil
}

func (r *PostgresRepository) getUserByTelegramID(telegramID int64) (*models.User, error) {
	query := `SELECT id, telegram_id, created_at FROM users WHERE telegram_id = $1`
	user := &models.User{}
	err := r.db.QueryRow(query, telegramID).Scan(&user.ID, &user.TelegramID, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *PostgresRepository) GetUserByID(id int) (*models.User, error) {
	query := `SELECT id, telegram_id, created_at FROM users WHERE id = $1`
	user := &models.User{}
	err := r.db.QueryRow(query, id).Scan(&user.ID, &user.TelegramID, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// --- Workouts ---

func (r *PostgresRepository) GetOrCreateWorkout(userID int, date string) (*models.Workout, error) {
	// Пытаемся найти существующую тренировку
	workout, err := r.GetWorkoutByUserAndDate(userID, date)
	if err == nil {
		return workout, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	// Создаем новую тренировку
	query := `INSERT INTO workouts (user_id, workout_date) VALUES ($1, $2) RETURNING id, user_id, workout_date, created_at`
	workout = &models.Workout{}
	err = r.db.QueryRow(query, userID, date).Scan(&workout.ID, &workout.UserID, &workout.WorkoutDate, &workout.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create workout: %w", err)
	}
	return workout, nil
}

func (r *PostgresRepository) GetWorkoutByID(id int) (*models.Workout, error) {
	query := `SELECT id, user_id, workout_date, created_at FROM workouts WHERE id = $1`
	workout := &models.Workout{}
	err := r.db.QueryRow(query, id).Scan(&workout.ID, &workout.UserID, &workout.WorkoutDate, &workout.CreatedAt)
	if err != nil {
		return nil, err
	}
	return workout, nil
}

func (r *PostgresRepository) GetWorkoutByUserAndDate(userID int, date string) (*models.Workout, error) {
	query := `SELECT id, user_id, workout_date, created_at FROM workouts WHERE user_id = $1 AND workout_date = $2`
	workout := &models.Workout{}
	err := r.db.QueryRow(query, userID, date).Scan(&workout.ID, &workout.UserID, &workout.WorkoutDate, &workout.CreatedAt)
	if err != nil {
		return nil, err
	}
	return workout, nil
}

// --- Exercises ---

func (r *PostgresRepository) CreateExercise(userID int, req models.CreateExerciseRequest) (*models.Exercise, error) {
	var muscleGroup, equipment sql.NullString
	if req.MuscleGroup != "" {
		muscleGroup = sql.NullString{String: req.MuscleGroup, Valid: true}
	}
	if req.Equipment != "" {
		equipment = sql.NullString{String: req.Equipment, Valid: true}
	}

	query := `INSERT INTO exercises (user_id, name, muscle_group, equipment) VALUES ($1, $2, $3, $4) 
			  ON CONFLICT (user_id, name) DO UPDATE SET muscle_group = $3, equipment = $4
			  RETURNING id, user_id, name, muscle_group, equipment, created_at`

	exercise := &models.Exercise{}
	err := r.db.QueryRow(query, userID, req.Name, muscleGroup, equipment).Scan(
		&exercise.ID, &exercise.UserID, &exercise.Name, &exercise.MuscleGroup, &exercise.Equipment, &exercise.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create exercise: %w", err)
	}

	// Обновляем подсказки
	r.UpdateSuggestion(userID, req.Name)

	return exercise, nil
}

func (r *PostgresRepository) GetExerciseByID(id int) (*models.Exercise, error) {
	query := `SELECT id, user_id, name, muscle_group, equipment, created_at FROM exercises WHERE id = $1`
	exercise := &models.Exercise{}
	err := r.db.QueryRow(query, id).Scan(&exercise.ID, &exercise.UserID, &exercise.Name, &exercise.MuscleGroup, &exercise.Equipment, &exercise.CreatedAt)
	if err != nil {
		return nil, err
	}
	return exercise, nil
}

func (r *PostgresRepository) GetExercisesByUser(userID int) ([]models.Exercise, error) {
	query := `SELECT id, user_id, name, muscle_group, equipment, created_at FROM exercises WHERE user_id = $1 ORDER BY name`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exercises []models.Exercise
	for rows.Next() {
		var e models.Exercise
		err := rows.Scan(&e.ID, &e.UserID, &e.Name, &e.MuscleGroup, &e.Equipment, &e.CreatedAt)
		if err != nil {
			return nil, err
		}
		exercises = append(exercises, e)
	}
	return exercises, rows.Err()
}

func (r *PostgresRepository) GetExerciseByUserAndName(userID int, name string) (*models.Exercise, error) {
	query := `SELECT id, user_id, name, muscle_group, equipment, created_at FROM exercises WHERE user_id = $1 AND name = $2`
	exercise := &models.Exercise{}
	err := r.db.QueryRow(query, userID, name).Scan(&exercise.ID, &exercise.UserID, &exercise.Name, &exercise.MuscleGroup, &exercise.Equipment, &exercise.CreatedAt)
	if err != nil {
		return nil, err
	}
	return exercise, nil
}

// --- Sets ---

func (r *PostgresRepository) CreateSet(workoutID, exerciseID int, req models.CreateSetRequest) (*models.Set, error) {
	query := `INSERT INTO sets (workout_id, exercise_id, weight, reps) VALUES ($1, $2, $3, $4) RETURNING id, workout_id, exercise_id, weight, reps, timestamp, created_at`
	set := &models.Set{}
	err := r.db.QueryRow(query, workoutID, exerciseID, req.Weight, req.Reps).Scan(
		&set.ID, &set.WorkoutID, &set.ExerciseID, &set.Weight, &set.Reps, &set.Timestamp, &set.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create set: %w", err)
	}
	return set, nil
}

func (r *PostgresRepository) GetSetsByWorkout(workoutID int) ([]models.Set, error) {
	query := `SELECT id, workout_id, exercise_id, weight, reps, timestamp, created_at FROM sets WHERE workout_id = $1 ORDER BY timestamp DESC`
	rows, err := r.db.Query(query, workoutID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sets []models.Set
	for rows.Next() {
		var s models.Set
		err := rows.Scan(&s.ID, &s.WorkoutID, &s.ExerciseID, &s.Weight, &s.Reps, &s.Timestamp, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		sets = append(sets, s)
	}
	return sets, rows.Err()
}

func (r *PostgresRepository) GetSetsByWorkoutAndExercise(workoutID, exerciseID int) ([]models.Set, error) {
	query := `SELECT id, workout_id, exercise_id, weight, reps, timestamp, created_at FROM sets WHERE workout_id = $1 AND exercise_id = $2 ORDER BY timestamp DESC`
	rows, err := r.db.Query(query, workoutID, exerciseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sets []models.Set
	for rows.Next() {
		var s models.Set
		err := rows.Scan(&s.ID, &s.WorkoutID, &s.ExerciseID, &s.Weight, &s.Reps, &s.Timestamp, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		sets = append(sets, s)
	}
	return sets, rows.Err()
}

func (r *PostgresRepository) GetSetsByExercise(exerciseID int) ([]models.Set, error) {
	query := `SELECT id, workout_id, exercise_id, weight, reps, timestamp, created_at FROM sets WHERE exercise_id = $1 ORDER BY timestamp DESC`
	rows, err := r.db.Query(query, exerciseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sets []models.Set
	for rows.Next() {
		var s models.Set
		err := rows.Scan(&s.ID, &s.WorkoutID, &s.ExerciseID, &s.Weight, &s.Reps, &s.Timestamp, &s.CreatedAt)
		if err != nil {
			return nil, err
		}
		sets = append(sets, s)
	}
	return sets, rows.Err()
}

// --- Suggestions ---

func (r *PostgresRepository) GetSuggestions(userID int, query string, limit int) ([]models.ExerciseSuggestion, error) {
	var sqlQuery string
	var args []interface{}

	if query != "" {
		sqlQuery = `SELECT user_id, exercise_name, last_used, usage_count FROM exercise_suggestions 
					WHERE user_id = $1 AND exercise_name ILIKE $2 
					ORDER BY usage_count DESC, last_used DESC LIMIT $3`
		args = []interface{}{userID, "%" + query + "%", limit}
	} else {
		sqlQuery = `SELECT user_id, exercise_name, last_used, usage_count FROM exercise_suggestions 
					WHERE user_id = $1 
					ORDER BY usage_count DESC, last_used DESC LIMIT $2`
		args = []interface{}{userID, limit}
	}

	rows, err := r.db.Query(sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var suggestions []models.ExerciseSuggestion
	for rows.Next() {
		var s models.ExerciseSuggestion
		err := rows.Scan(&s.UserID, &s.Name, &s.LastUsed, &s.UsageCount)
		if err != nil {
			return nil, err
		}
		suggestions = append(suggestions, s)
	}
	return suggestions, rows.Err()
}

func (r *PostgresRepository) UpdateSuggestion(userID int, exerciseName string) error {
	query := `INSERT INTO exercise_suggestions (user_id, exercise_name, usage_count) VALUES ($1, $2, 1)
			  ON CONFLICT (user_id, exercise_name) DO UPDATE SET last_used = NOW(), usage_count = exercise_suggestions.usage_count + 1`
	_, err := r.db.Exec(query, userID, exerciseName)
	return err
}

// --- Statistics ---

func (r *PostgresRepository) GetUserStatistics(userID int) (*models.ProfileResponse, error) {
	stats := &models.ProfileResponse{}

	// Получаем telegram_id и created_at
	user, err := r.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	stats.UserID = user.ID
	stats.TelegramID = user.TelegramID
	stats.CreatedAt = user.CreatedAt.Format(time.RFC3339)

	// Количество тренировок
	err = r.db.QueryRow(`SELECT COUNT(*) FROM workouts WHERE user_id = $1`, userID).Scan(&stats.TotalWorkouts)
	if err != nil {
		return nil, err
	}

	// Количество сетов
	err = r.db.QueryRow(`SELECT COUNT(*) FROM sets s JOIN workouts w ON s.workout_id = w.id WHERE w.user_id = $1`, userID).Scan(&stats.TotalSets)
	if err != nil {
		return nil, err
	}

	// Общий поднятый вес
	err = r.db.QueryRow(`SELECT COALESCE(SUM(s.weight * s.reps), 0) FROM sets s JOIN workouts w ON s.workout_id = w.id WHERE w.user_id = $1`, userID).Scan(&stats.TotalWeightLifted)
	if err != nil {
		return nil, err
	}

	// Любимое упражнение (по количеству сетов)
	var favoriteExercise sql.NullString
	err = r.db.QueryRow(`
		SELECT e.name FROM sets s 
		JOIN workouts w ON s.workout_id = w.id 
		JOIN exercises e ON s.exercise_id = e.id 
		WHERE w.user_id = $1 
		GROUP BY e.name 
		ORDER BY COUNT(*) DESC 
		LIMIT 1`, userID).Scan(&favoriteExercise)
	if err == nil && favoriteExercise.Valid {
		stats.FavoriteExercise = &favoriteExercise.String
	}

	return stats, nil
}

func (r *PostgresRepository) GetWorkoutExercises(workoutID int) ([]models.WorkoutExercise, error) {
	query := `
		SELECT e.id, e.name, e.muscle_group, e.equipment, COUNT(s.id) as sets_count, COALESCE(SUM(s.weight * s.reps), 0) as total_volume
		FROM exercises e
		JOIN sets s ON e.id = s.exercise_id
		WHERE s.workout_id = $1
		GROUP BY e.id, e.name, e.muscle_group, e.equipment
		ORDER BY MIN(s.timestamp)`

	rows, err := r.db.Query(query, workoutID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exercises []models.WorkoutExercise
	for rows.Next() {
		var we models.WorkoutExercise
		err := rows.Scan(&we.ExerciseID, &we.Name, &we.MuscleGroup, &we.Equipment, &we.SetsCount, &we.TotalVolume)
		if err != nil {
			return nil, err
		}
		exercises = append(exercises, we)
	}
	return exercises, rows.Err()
}

func (r *PostgresRepository) GetWorkoutDuration(workoutID int) (int, error) {
	var duration sql.NullInt32
	query := `
		SELECT EXTRACT(EPOCH FROM (MAX(timestamp) - MIN(timestamp))) / 60 
		FROM sets WHERE workout_id = $1`
	err := r.db.QueryRow(query, workoutID).Scan(&duration)
	if err != nil || !duration.Valid {
		return 0, nil
	}
	return int(duration.Int32), nil
}

func (r *PostgresRepository) GetPersonalRecord(exerciseID int) (*models.PersonalRecord, error) {
	query := `
		SELECT weight, reps, timestamp 
		FROM sets 
		WHERE exercise_id = $1 
		ORDER BY (weight * (36.0 / (37.0 - reps))) DESC 
		LIMIT 1`

	var pr models.PersonalRecord
	var timestamp time.Time
	err := r.db.QueryRow(query, exerciseID).Scan(&pr.Weight, &pr.Reps, &timestamp)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	pr.OneRM = models.CalculateOneRM(pr.Weight, pr.Reps)
	pr.Date = timestamp.Format("2006-01-02")
	return &pr, nil
}

func (r *PostgresRepository) GetExerciseStatistics(exerciseID int, period string) (*models.ExerciseStatisticsResponse, error) {
	// Получаем информацию об упражнении
	exercise, err := r.GetExerciseByID(exerciseID)
	if err != nil {
		return nil, err
	}

	stats := &models.ExerciseStatisticsResponse{
		ExerciseID:   exercise.ID,
		ExerciseName: exercise.Name,
		Period:       period,
	}

	// Определяем период
	var dateFrom string
	switch period {
	case "7d":
		dateFrom = time.Now().AddDate(0, 0, -7).Format("2006-01-02")
	case "30d":
		dateFrom = time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	case "90d":
		dateFrom = time.Now().AddDate(0, 0, -90).Format("2006-01-02")
	case "1y":
		dateFrom = time.Now().AddDate(-1, 0, 0).Format("2006-01-02")
	default:
		dateFrom = "1970-01-01"
	}

	// Максимальный вес
	var maxWeight models.RecordValue
	err = r.db.QueryRow(`
		SELECT weight, w.workout_date 
		FROM sets s 
		JOIN workouts w ON s.workout_id = w.id 
		WHERE s.exercise_id = $1 AND w.workout_date >= $2
		ORDER BY weight DESC LIMIT 1`, exerciseID, dateFrom).Scan(&maxWeight.Value, &maxWeight.Date)
	if err == nil {
		stats.Records.MaxWeight = &maxWeight
	}

	// Максимальные повторения
	var maxReps models.RecordValue
	err = r.db.QueryRow(`
		SELECT reps, w.workout_date 
		FROM sets s 
		JOIN workouts w ON s.workout_id = w.id 
		WHERE s.exercise_id = $1 AND w.workout_date >= $2
		ORDER BY reps DESC LIMIT 1`, exerciseID, dateFrom).Scan(&maxReps.Value, &maxReps.Date)
	if err == nil {
		stats.Records.MaxReps = &maxReps
	}

	// Максимальный 1RM
	var maxOneRM models.RecordValue
	err = r.db.QueryRow(`
		SELECT (weight * (36.0 / (37.0 - reps))) as one_rm, w.workout_date 
		FROM sets s 
		JOIN workouts w ON s.workout_id = w.id 
		WHERE s.exercise_id = $1 AND w.workout_date >= $2
		ORDER BY one_rm DESC LIMIT 1`, exerciseID, dateFrom).Scan(&maxOneRM.Value, &maxOneRM.Date)
	if err == nil {
		stats.Records.MaxOneRM = &maxOneRM
	}

	// Максимальный объем за тренировку
	var maxVolume models.RecordValue
	err = r.db.QueryRow(`
		SELECT SUM(weight * reps) as volume, w.workout_date 
		FROM sets s 
		JOIN workouts w ON s.workout_id = w.id 
		WHERE s.exercise_id = $1 AND w.workout_date >= $2
		GROUP BY w.workout_date 
		ORDER BY volume DESC LIMIT 1`, exerciseID, dateFrom).Scan(&maxVolume.Value, &maxVolume.Date)
	if err == nil {
		stats.Records.MaxVolume = &maxVolume
	}

	// Данные для графика (последние 10 тренировок)
	query := `
		SELECT w.workout_date, MAX(s.weight) as max_weight, MAX(s.weight * (36.0 / (37.0 - s.reps))) as max_one_rm
		FROM sets s 
		JOIN workouts w ON s.workout_id = w.id 
		WHERE s.exercise_id = $1 AND w.workout_date >= $2
		GROUP BY w.workout_date 
		ORDER BY w.workout_date DESC 
		LIMIT 10`

	rows, err := r.db.Query(query, exerciseID, dateFrom)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chartData []models.ChartDataPoint
	for rows.Next() {
		var cp models.ChartDataPoint
		err := rows.Scan(&cp.Date, &cp.MaxWeight, &cp.MaxOneRM)
		if err != nil {
			return nil, err
		}
		chartData = append([]models.ChartDataPoint{cp}, chartData...) // Reverse order
	}
	stats.ChartData = chartData

	return stats, nil
}
