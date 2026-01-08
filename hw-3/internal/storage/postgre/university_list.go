package postgre

import (
	"context"
	"fmt"
	"hw3/internal/model"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)


type UniversityRepository struct {
	pgdb *pgxpool.Pool
}


func NewUniversity(pgdb *pgxpool.Pool) *UniversityRepository {
	return &UniversityRepository{pgdb: pgdb}
}


func (r *UniversityRepository) GetStudentByID(ctx context.Context, id int) (*model.Student, error) {
	query := `
		SELECT 
			s.id,
			s.first_name,
			s.last_name,
			s.email,
			s.phone_number,
			s.date_of_birth::text,
			s.gender,
			s.group_id,
			sg.name as group_name
		FROM student s
		LEFT JOIN student_group sg ON s.group_id = sg.id
		WHERE s.id = $1
	`

	var student model.Student
	var email, phoneNumber, dateOfBirth, gender *string
	var groupID *int
	var groupName *string

	err := r.pgdb.QueryRow(ctx, query, id).Scan(
		&student.ID,
		&student.FirstName,
		&student.LastName,
		&email,
		&phoneNumber,
		&dateOfBirth,
		&gender,
		&groupID,
		&groupName,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get student by id: %w", err)
	}

	student.Email = email
	student.PhoneNumber = phoneNumber
	student.DateOfBirth = dateOfBirth
	student.Gender = gender

	return &student, nil
}


func (r *UniversityRepository) GetAllSchedules(ctx context.Context) ([]model.Schedule, error) {
	query := `
		SELECT 
			s.id,
			s.subject_name,
			s.day_of_week,
			s.time_start,
			s.time_end,
			s.group_id,
			s.faculty_id,
			sg.name as group_name
		FROM schedule s
		LEFT JOIN student_group sg ON s.group_id = sg.id
		ORDER BY s.day_of_week, s.time_start
	`

	rows, err := r.pgdb.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all schedules: %w", err)
	}
	defer rows.Close()

	schedules := make([]model.Schedule, 0)
	rowCount := 0
	log.Printf("Starting to iterate rows...")
	for rows.Next() {
		rowCount++
		var schedule model.Schedule
		var groupID, facultyID *int
		var groupName *string

		err := rows.Scan(
			&schedule.ID,
			&schedule.SubjectName,
			&schedule.DayOfWeek,
			&schedule.TimeStart,
			&schedule.TimeEnd,
			&groupID,
			&facultyID,
			&groupName,
		)
		if err != nil {
			log.Printf("Scan error on row %d: %v", rowCount, err)
			return nil, fmt.Errorf("failed to scan schedule: %w", err)
		}

		schedule.GroupID = groupID
		schedule.FacultyID = facultyID
		schedule.GroupName = groupName

		schedules = append(schedules, schedule)
		log.Printf("Successfully scanned schedule ID: %d, Subject: %s", schedule.ID, schedule.SubjectName)
	}

	if err := rows.Err(); err != nil {
		log.Printf("Rows iteration error: %v", err)
		return nil, fmt.Errorf("error iterating schedules: %w", err)
	}

	return schedules, nil
}


func (r *UniversityRepository) GetSchedulesByGroupID(ctx context.Context, groupID int) ([]model.Schedule, error) {
	query := `
		SELECT 
			s.id,
			s.subject_name,
			s.day_of_week,
			s.time_start,
			s.time_end,
			s.group_id,
			s.faculty_id,
			sg.name as group_name
		FROM schedule s
		LEFT JOIN student_group sg ON s.group_id = sg.id
		WHERE s.group_id = $1
		ORDER BY s.day_of_week, s.time_start
	`

	rows, err := r.pgdb.Query(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedules by group id: %w", err)
	}
	defer rows.Close()

	schedules := make([]model.Schedule, 0)
	for rows.Next() {
		var schedule model.Schedule
		var gID, facultyID *int
		var groupName *string

		err := rows.Scan(
			&schedule.ID,
			&schedule.SubjectName,
			&schedule.DayOfWeek,
			&schedule.TimeStart,
			&schedule.TimeEnd,
			&gID,
			&facultyID,
			&groupName,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan schedule: %w", err)
		}

		schedule.GroupID = gID
		schedule.FacultyID = facultyID
		schedule.GroupName = groupName

		schedules = append(schedules, schedule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating schedules: %w", err)
	}

	return schedules, nil
}