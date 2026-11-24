package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"url.sortener/iternal/model"
	"url.sortener/iternal/repository"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

type ShortenService struct {
	repo       *repository.URLRepository
	codeLength int
	baseURL    string
}

func NewShortenService(repo *repository.URLRepository, codeLength int, baseURL string) *ShortenService {
	return &ShortenService{
		repo:       repo,
		codeLength: codeLength,
		baseURL:    baseURL,
	}
}

func (s *ShortenService) Shorten(ctx context.Context, originalURL string) (string, error) {
	for range 5 {
		code, err := generateCode(s.codeLength)
		if err != nil {
			return "", fmt.Errorf("generate code: %w", err)
		}

		url := model.URL{
			Code:        code,
			OriginalURL: originalURL,
			CreatedAt:   time.Now(),
		}

		err = s.repo.Create(context.Background(), &url)
		if err != nil {
			continue
		}

		return fmt.Sprintf("%s/%s", s.baseURL, code), nil
	}

	return "", fmt.Errorf("failed to generate unique code after retries")
}

func generateCode(length int) (string, error) {
	code := make([]byte, length)

	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}

		code[i] = alphabet[n.Int64()]
	}

	return string(code), nil
}

func (s *ShortenService) GetOriginalURL(ctx context.Context, code string) (string, error) {
	url, err := s.repo.FindByCode(ctx, code)
	if err != nil {
		return "", fmt.Errorf("find original url: %w", err)
	}

	return url.OriginalURL, nil
}
