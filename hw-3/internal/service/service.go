package service

import (
	"context"
	"fmt"
	"hw3/internal/model"
	"hw3/internal/storage"
)


type IService interface {
	GetStudentByID(ctx context.Context, id int) (*model.Student, error)
	GetAllSchedules(ctx context.Context) ([]model.Schedule, error)
	GetSchedulesByGroupID(ctx context.Context, groupID int) ([]model.Schedule, error)
}


type Service struct {
	storage *storage.UniversityStorage
}


func NewService(storage *storage.UniversityStorage) IService {
	return &Service{
		storage: storage,
	}
}


func (s *Service) GetStudentByID(ctx context.Context, id int) (*model.Student, error) {
	student, err := s.storage.UniversityList.GetStudentByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get student: %w", err)
	}

	return student, nil
}


func (s *Service) GetAllSchedules(ctx context.Context) ([]model.Schedule, error) {
	schedules, err := s.storage.UniversityList.GetAllSchedules(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get all schedules: %w", err)
	}

	return schedules, nil
}


func (s *Service) GetSchedulesByGroupID(ctx context.Context, groupID int) ([]model.Schedule, error) {
	schedules, err := s.storage.UniversityList.GetSchedulesByGroupID(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedules by group id: %w", err)
	}

	return schedules, nil
}