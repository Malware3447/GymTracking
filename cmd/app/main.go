package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	_ "github.com/lib/pq"

	"gymtracking/internal/db/pg"
	handlers "gymtracking/internal/handlers"
	authMiddleware "gymtracking/internal/middleware"
)

func main() {
	// Получаем параметры подключения к БД
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "gymtracking")

	// Формируем строку подключения
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	// Подключаемся к БД
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Проверяем подключение
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Connected to database successfully")

	// Создаем репозиторий
	repo := pg.NewRepository(db)

	// Создаем обработчики
	handler := handlers.NewHandler(repo)

	// Настраиваем роутер
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Telegram-Init-Data", "X-Telegram-User-ID"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Статические файлы
	workDir, _ := os.Getwd()
	filesDir := http.Dir(workDir + "/frontend")
	FileServer(r, "/", filesDir)

	// API роуты с авторизацией
	r.Route("/api", func(r chi.Router) {
		// Применяем auth middleware ко всем API роутам
		r.Use(authMiddleware.AuthMiddleware(repo))

		// Profile
		r.Get("/profile", handler.GetProfile)

		// Workouts
		r.Get("/workouts/{date}", handler.GetWorkout)

		// Exercises
		r.Get("/exercises/suggestions", handler.GetExerciseSuggestions)
		r.Post("/exercises", handler.CreateExercise)

		// Sets
		r.Get("/workouts/{date}/exercises/{exercise_id}/sets", handler.GetExerciseSets)
		r.Post("/workouts/{date}/exercises/{exercise_id}/sets", handler.CreateSet)

		// Statistics
		r.Get("/exercises/{exercise_id}/statistics", handler.GetExerciseStatistics)
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Получаем порт
	port := getEnv("PORT", "8080")
	addr := ":" + port

	log.Printf("Server starting on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// FileServer раздает статические файлы
func FileServer(r chi.Router, path string, root http.FileSystem) {
	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", http.StatusMovedPermanently).ServeHTTP)
		path += "/"
	}
	path += "*"

	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(root))
		fs.ServeHTTP(w, r)
	})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
