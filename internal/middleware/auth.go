package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"gymtracking/internal/db/pg"
	"gymtracking/internal/models"
)

// ContextKey тип для ключей контекста
type ContextKey string

const UserContextKey ContextKey = "user"

// AuthMiddleware создает middleware для извлечения пользователя из initData
// TODO: Добавить валидацию initData с bot_token в продакшене
func AuthMiddleware(repo pg.Repository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Получаем initData из заголовка
			initData := r.Header.Get("X-Telegram-Init-Data")
			if initData == "" {
				// Для разработки: можно передать telegram_id напрямую
				telegramIDStr := r.Header.Get("X-Telegram-User-ID")
				if telegramIDStr == "" {
					respondWithError(w, http.StatusUnauthorized, "Missing Telegram authentication data")
					return
				}

				// Парсим telegram_id
				var telegramID int64
				if _, err := fmt.Sscanf(telegramIDStr, "%d", &telegramID); err != nil {
					respondWithError(w, http.StatusUnauthorized, "Invalid user ID")
					return
				}

				// Получаем или создаем пользователя
				user, err := repo.GetOrCreateUser(telegramID)
				if err != nil {
					respondWithError(w, http.StatusInternalServerError, "Failed to authenticate user")
					return
				}

				// Добавляем пользователя в контекст
				ctx := context.WithValue(r.Context(), UserContextKey, user)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// Парсим initData (формат: query string)
			// TODO: Добавить валидацию initData с bot_token в продакшене
			userID := extractUserIDFromInitData(initData)
			if userID == 0 {
				respondWithError(w, http.StatusUnauthorized, "Invalid init data")
				return
			}

			// Получаем или создаем пользователя
			user, err := repo.GetOrCreateUser(userID)
			if err != nil {
				respondWithError(w, http.StatusInternalServerError, "Failed to authenticate user")
				return
			}

			// Добавляем пользователя в контекст
			ctx := context.WithValue(r.Context(), UserContextKey, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// extractUserIDFromInitData извлекает user.id из initData
// TODO: Добавить валидацию initData с bot_token в продакшене
func extractUserIDFromInitData(initData string) int64 {
	// initData имеет формат: query string (key=value&key=value)
	// user данные в формате JSON в параметре "user"

	parts := strings.Split(initData, "&")
	for _, part := range parts {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}

		key, err := decodeURIComponent(kv[0])
		if err != nil {
			continue
		}

		if key == "user" {
			value, err := decodeURIComponent(kv[1])
			if err != nil {
				continue
			}

			var userData struct {
				ID int64 `json:"id"`
			}
			if err := json.Unmarshal([]byte(value), &userData); err != nil {
				continue
			}
			return userData.ID
		}
	}

	return 0
}

// decodeURIComponent декодирует URL-encoded строку
func decodeURIComponent(s string) (string, error) {
	// Простая реализация - заменяем %XX на соответствующие символы
	result := strings.Builder{}
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			var hex byte
			for j := 0; j < 2; j++ {
				c := s[i+1+j]
				var digit byte
				switch {
				case c >= '0' && c <= '9':
					digit = c - '0'
				case c >= 'A' && c <= 'F':
					digit = c - 'A' + 10
				case c >= 'a' && c <= 'f':
					digit = c - 'a' + 10
				default:
					return "", fmt.Errorf("invalid hex")
				}
				hex = hex*16 + digit
			}
			result.WriteByte(hex)
			i += 2
		} else if s[i] == '+' {
			result.WriteByte(' ')
		} else {
			result.WriteByte(s[i])
		}
	}
	return result.String(), nil
}

// GetUserFromContext извлекает пользователя из контекста
func GetUserFromContext(ctx context.Context) (*models.User, bool) {
	user, ok := ctx.Value(UserContextKey).(*models.User)
	return user, ok
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(models.ErrorResponse{Error: message})
}
