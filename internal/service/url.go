package service

import (
	"context"
	"math/rand"
	"time"
)

type URLRepository interface {
	Create(ctx context.Context, originalUrl string, shortCode string) (int64, error)
	GetByShortCode(ctx context.Context, shortCode string) (originalUrl string, err error)
}

type service struct {
	urlRepository URLRepository
}

func newService(urlRepository URLRepository) *service {
	return &service{urlRepository: urlRepository}
}

func (s *service) ShortenURL(ctx context.Context, originalUrl string) (string, error) {
	symbols := []byte("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	seed := rand.NewSource(time.Now().UnixNano())
	random := rand.New(seed)
	var rShortCode [6]byte
	for i := range rShortCode {
		rShortCode[i] = symbols[random.Intn(len(symbols))]
	}
	shortCode := string(rShortCode[:])
	_, err := s.urlRepository.Create(ctx, originalUrl, shortCode)
	if err != nil {
		return "", err
	}
	return shortCode, nil
}

func (s *service) GetOriginalURL(ctx context.Context, shortCode string) (originalUrl string, err error) {
	originalUrl, err = s.urlRepository.GetByShortCode(ctx, shortCode)
	if err != nil {
		return "", err
	}
	return originalUrl, nil
}
