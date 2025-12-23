package services

import (
	"context"
	"time"
)

type OCRService interface {
	Extract(ctx context.Context, receiptURL string) (OCRResult, error)
}

type MockOCRService struct{}

func (m MockOCRService) Extract(ctx context.Context, receiptURL string) (OCRResult, error) {
	return OCRResult{
		Text:       "TOTAL 128500",
		JSON:       "{}",
		Amount:     128500,
		Confidence: 62,
		Merchant:   "Unknown",
	}, nil
}

func NewMockOCRService() MockOCRService {
	return MockOCRService{}
}

func withTimeout(ctx context.Context, timeout time.Duration, fn func(context.Context) (OCRResult, error)) (OCRResult, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return fn(ctx)
}
