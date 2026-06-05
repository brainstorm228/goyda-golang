// Пакет service содержит бизнес-логику приложения.
// "Бизнес-логика" — это правила, специфичные для задачи:
// проверить права доступа, применить скидку, отправить уведомление и т.д.
//
// Сейчас логика простая: если пользователь не найден — вернуть понятную ошибку.
// Но в будущем здесь можно добавить: кэш, логирование, отправку email и т.д.
// И handler при этом менять не придётся — он работает только с сервисом.
package service

import (
	"context"
	"database/sql" // нужен для проверки sql.ErrNoRows
	"errors"       // стандартная библиотека для создания ошибок

	"myapp/internal/model"
	"myapp/internal/repository"
)

// UserService содержит ссылку на репозиторий.
// Сервис не знает, как устроена база данных — он просто вызывает методы репозитория.
// Это позволяет легко заменить PostgreSQL на MySQL или Redis,
// изменив только репозиторий, но не сервис.
type UserService struct {
	repo *repository.UserRepository
}

// NewUserService — конструктор. Принимает репозиторий, возвращает сервис.
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// GetUser получает пользователя по ID.
// Вся "умная" обработка ошибок происходит здесь, а не в handler или repository.
func (s *UserService) GetUser(ctx context.Context, id int) (*model.User, error) {
	user, err := s.repo.GetByID(ctx, id)

	// errors.Is — правильный способ сравнить ошибку в Go.
	// Не используй err == sql.ErrNoRows напрямую, потому что ошибка
	// могла быть "обёрнута" (wrapped) по пути — errors.Is это учитывает.
	if errors.Is(err, sql.ErrNoRows) {
		// Репозиторий вернул техническую ошибку "строка не найдена".
		// Мы заменяем её на понятное сообщение для клиента API.
		// Handler не должен знать про sql.ErrNoRows — это детали реализации БД.
		return nil, errors.New("user not found")
	}

	// Если ошибка другая (например, нет связи с БД) — возвращаем как есть.
	// Если ошибки нет — user будет заполнен, err == nil.
	return user, err
}
