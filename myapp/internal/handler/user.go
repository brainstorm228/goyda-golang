// Пакет handler отвечает за HTTP: принять запрос, достать параметры,
// вызвать сервис и отправить JSON-ответ.
// Handler ничего не знает про базу данных — это не его забота.
package handler

import (
	"encoding/json" // стандартная библиотека для работы с JSON
	"net/http"      // стандартная библиотека HTTP
	"strconv"       // для конвертации строк в числа

	"github.com/go-chi/chi/v5" // роутер chi — для извлечения параметров из URL
	"myapp/internal/service"
)

// UserHandler хранит ссылку на сервис.
// Handler не обращается к БД напрямую — только через сервис.
type UserHandler struct {
	service *service.UserService
}

// NewUserHandler — конструктор.
func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{service: svc}
}

// GetUser обрабатывает HTTP-запрос GET /api/v1/users/{user_id}.
//
// Параметры:
//   w http.ResponseWriter — объект, в который мы пишем ответ клиенту.
//                           Через него задаём статус (200, 404...) и тело (JSON).
//   r *http.Request       — объект входящего запроса. Содержит URL, заголовки,
//                           тело запроса, параметры пути и т.д.
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	// Шаг 1: Извлечь user_id из URL.
	//
	// chi.URLParam читает переменную часть маршрута.
	// Для запроса GET /api/v1/users/42 вернёт строку "42".
	// Для запроса GET /api/v1/users/abc вернёт строку "abc".
	// Всегда строка — HTTP работает только с текстом.
	idStr := chi.URLParam(r, "user_id")

	// Шаг 2: Преобразовать строку в число.
	//
	// strconv.Atoi = "ASCII to Integer" — конвертирует строку в int.
	// Возвращает два значения: число и ошибку.
	// Если строка "42" — вернёт (42, nil).
	// Если строка "abc" — вернёт (0, error) потому что "abc" — не число.
	id, err := strconv.Atoi(idStr)
	if err != nil {
		// Клиент прислал не число в URL — это его ошибка (400 Bad Request).
		//
		// w.WriteHeader устанавливает HTTP-статус ответа.
		// Статус нужно установить ДО записи тела — иначе Go установит 200 автоматически.
		w.WriteHeader(http.StatusBadRequest) // 400

		// Устанавливаем заголовок Content-Type.
		// Это говорит клиенту (Postman, браузеру): "тело ответа — это JSON".
		w.Header().Set("Content-Type", "application/json")

		// json.NewEncoder(w).Encode(...) делает две вещи:
		//   1. Преобразует Go-объект в JSON-строку (сериализация)
		//   2. Записывает эту строку напрямую в w (то есть отправляет клиенту)
		//
		// map[string]string{"error": "invalid user id"} — это анонимная карта
		// (словарь). В JSON она выглядит как: {"error": "invalid user id"}
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid user id"})
		return // прекращаем выполнение функции — больше делать нечего
	}

	// Шаг 3: Вызвать сервис.
	//
	// r.Context() возвращает контекст текущего HTTP-запроса.
	// Если клиент закроет соединение — контекст отменится, и запрос к БД тоже.
	user, err := h.service.GetUser(r.Context(), id)
	if err != nil {
		// Сервис вернул ошибку — значит пользователь не найден.
		// 404 Not Found — стандартный статус "ресурс не существует".
		w.WriteHeader(http.StatusNotFound) // 404
		w.Header().Set("Content-Type", "application/json")

		// err.Error() возвращает текст ошибки: "user not found"
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	// Шаг 4: Отправить успешный ответ.
	//
	// Заголовок нужно установить ДО вызова Encode.
	// Encode внутри вызывает w.Write, после чего заголовки уже нельзя изменить.
	w.Header().Set("Content-Type", "application/json")

	// Encode превратит структуру User в JSON и отправит клиенту.
	// Go автоматически использует теги json:"..." из структуры User.
	// Статус 200 OK установится автоматически (это дефолт).
	json.NewEncoder(w).Encode(user)
}
