package storage

import (
	"context"
	"hw3/internal/config"
	"hw3/internal/model"
	"hw3/internal/storage/postgre"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UniversityStorage struct {
	Pg            *pgxpool.Pool
	UniversityList IUniversityRepository
}

type IUniversityRepository interface {
	GetStudentByID(ctx context.Context, id int) (*model.Student, error)
	GetAllSchedules(ctx context.Context) ([]model.Schedule, error)
	GetSchedulesByGroupID(ctx context.Context, groupID int) ([]model.Schedule, error)
}

func NewUniversityRepository(conf *config.Config) (*UniversityStorage, error) {
	dsn := conf.PostgreSQL.GetDSN()
	log.Printf("Connecting to PostgreSQL: host=%s, port=%s, user=%s, database=%s", 
		conf.PostgreSQL.Host, 
		conf.PostgreSQL.Port, 
		conf.PostgreSQL.User, 
		conf.PostgreSQL.Database)
	
	pgDB, err := postgre.Dial(dsn)
	if err != nil {
		log.Printf("ERROR: Failed to create database connection: %v", err)
		return nil, err
	}

	var storage UniversityStorage

	if pgDB != nil {
		storage.Pg = pgDB
		storage.UniversityList = postgre.NewUniversity(storage.Pg)
	}

	return &storage, nil
}