package service

import (
	"context"
	"math/rand"
	"time"
)

type urlRepository interface {
	Create(ctx context.Context, originalUrl string, shortCode string) (int64, error)
	GetByShortCode(ctx context.Context, shortCode string) (originalUrl string, err error)
}

type Service struct {
	urlRepository urlRepository
}

func NewService(urlRepository urlRepository) *Service {
	return &Service{urlRepository: urlRepository}
}

func (s *Service) ShortenURL(ctx context.Context, originalUrl string) (string, error) {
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

func (s *Service) GetOriginalURL(ctx context.Context, shortCode string) (originalUrl string, err error) {
	originalUrl, err = s.urlRepository.GetByShortCode(ctx, shortCode)
	if err != nil {
		return "", err
	}
	return originalUrl, nil
}
