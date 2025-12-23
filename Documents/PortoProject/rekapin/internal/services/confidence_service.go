package services

type ConfidenceService struct{}

func NewConfidenceService() ConfidenceService {
	return ConfidenceService{}
}

func (c ConfidenceService) ScoreChat() int {
	return 85
}

func (c ConfidenceService) ScoreOCR(base int) int {
	if base < 0 {
		return 0
	}
	if base > 100 {
		return 100
	}
	return base
}
