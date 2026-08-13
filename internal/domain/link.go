package domain

import (
	"errors"
	"time"
)

type Link struct {
	ID          int64      //уникальный id
	OriginalUrl string     // оригинальная ссылка
	ShortCode   string     // короткий код
	CreatedAt   time.Time  // дата создания
	UpdatedAt   time.Time  // дата обновления
	ClickCount  int        // счетчик переходов
	ExpiresAt   *time.Time //действует ссылка или нет
}

func NewLink(OriginalUrl string) (*Link, error) {
	originalURL := OriginalUrl
	if originalURL == "" {
		return nil, errors.New("url cannot be empty")
	}
	return &Link{
		OriginalUrl: originalURL,
		ShortCode:   "",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		ClickCount:  0,
		ExpiresAt:   nil,
	}, nil
}

func (l *Link) IncrementClick() {
	l.ClickCount = l.ClickCount + 1
	l.UpdatedAt = time.Now().UTC()
}

func (l *Link) IsExpired() bool {
	if l.ExpiresAt == nil {
		return false
	}
	return time.Now().UTC().After(*l.ExpiresAt)
}
