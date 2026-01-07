
-- Select all students with all their data
SELECT
    s.id AS student_id,
    s.first_name,
    s.last_name,
    s.email,
    s.phone_number,
    s.date_of_birth,
    s.gender,

    sg.id AS group_id,
    sg.name AS group_name,

    f.id AS faculty_id,
    f.name AS faculty_name

FROM student s
INNER JOIN student_group sg ON s.group_id = sg.id
INNER JOIN faculty f ON sg.faculty_id = f.id

ORDER BY
    f.name,
    sg.name,
    s.last_name,
    s.first_name;


-- All faculties, even ones without students at all
SELECT
    f.id AS faculty_id,
    f.name AS faculty_name,
    sg.id AS group_id,
    sg.name AS group_name
FROM student_group sg
RIGHT JOIN faculty f ON sg.faculty_id = f.id
ORDER BY f.name, sg.name;


-- All schedule entries, even for groups that don't exist
SELECT
    sch.id AS schedule_id,
    sch.subject_name,
    sch.day_of_week,
    sg.id AS group_id,
    sg.name AS group_name,
    f.id AS faculty_id,
    f.name AS faculty_name
FROM student_group sg
RIGHT JOIN schedule sch ON sg.id = sch.group_id
LEFT JOIN faculty f ON sch.faculty_id = f.id 
ORDER BY sch.day_of_week, sch.time_start;


-- Show all faculties and all student groups
SELECT
    f.id AS faculty_id,
    f.name AS faculty_name,
    sg.id AS group_id,
    sg.name AS group_name
FROM faculty f
FULL OUTER JOIN student_group sg ON f.id = sg.faculty_id
ORDER BY f.name, sg.name;
