package server

import (
	"hw3/internal/config"
	"hw3/internal/service"
	"hw3/internal/storage"
)

// Все сервисы
type ServerServices struct {
	Srv service.IService
}

// Создать все сервисы
func newServices(conf *config.Config, universityStorage *storage.UniversityStorage) (*ServerServices, error) {
	// Создаем сервисы
	srv := service.NewService(universityStorage)

	return &ServerServices{
		Srv: srv,
	}, nil
}