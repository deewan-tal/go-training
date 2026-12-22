package alarm

import (
	"context"
	"errors"
)

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) GetAlarm(ctx context.Context, id string) (*Alarm, error) {
	return s.repository.GetByID(id)
}

func (s *Service) CreateAlarm(ctx context.Context, req CreateAlarmRequest) (*Alarm, error) {
	if req.Network == "" {
		return nil, errors.New("network is required")
	}

	if req.Severity == "" {
		return nil, errors.New("severity is required")
	}

	// later: create alarm through repository

	return nil, nil
}
