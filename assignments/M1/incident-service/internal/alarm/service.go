package alarm

import "context"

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
