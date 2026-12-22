package alarm

import "errors"

type Repository interface {
	GetByID(Id string) (*Alarm, error)
}

type InMemoryRepository struct {
	alarms map[string]Alarm
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		alarms: map[string]Alarm{
			"123": {
				ID:     "123",
				Status: "active",
			},
			"456": {
				ID:     "456",
				Status: "resolved",
			},
		},
	}
}

func (r *InMemoryRepository) GetByID(id string) (*Alarm, error) {
	alarm, exists := r.alarms[id]

	if !exists {
		return nil, errors.New("alarm not found")
	}

	return &alarm, nil
}
