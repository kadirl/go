-- Create a faculty.
INSERT INTO faculty (name)
VALUES ('Computer Science');


-- Create a student group.
INSERT INTO student_group (name, faculty_id)
SELECT 'CS101', id FROM faculty
WHERE name = 'Computer Science';


-- Create a student with the student group from above.
INSERT INTO student (first_name,
                     last_name,
                     email,
                     phone_number,
                     date_of_birth,
                     gender,
                     group_id)
SELECT
    'John',
    'Doe',
    'john.doe@edu.com',
    '77057057055',
    '1990-01-01',
    'male',
    id
FROM student_group
WHERE name = 'CS101';


-- Create a schedule for the student group from the above
INSERT INTO schedule (subject_name,
                      day_of_week,
                      time_start,
                      time_end,
                      group_id)
SELECT
    'Databases',
    1,
    TIMESTAMPTZ '2026-02-10 09:00',
    TIMESTAMPTZ '2026-02-10 10:30',
    sg.id
FROM student_group sg
WHERE sg.name = 'CS101';


-- Some random data without говнокод like above.

-- Insert new faculty
INSERT INTO faculty (name)
VALUES ('Mathematics');


-- Insert student groups
INSERT INTO student_group (name, faculty_id)
SELECT 'CS102', id
FROM faculty
WHERE name = 'Computer Science';

INSERT INTO student_group (name, faculty_id)
SELECT 'MATH201', id
FROM faculty
WHERE name = 'Mathematics';

INSERT INTO student (
    first_name,
    last_name,
    email,
    phone_number,
    date_of_birth,
    gender,
    group_id
)
SELECT
    'Alice',
    'Smith',
    'alice.smith@edu.com',
    '77051112233',
    '1992-05-15',
    'female',
    id
FROM student_group
WHERE name = 'CS102';

INSERT INTO student (
    first_name,
    last_name,
    email,
    phone_number,
    date_of_birth,
    gender,
    group_id
)
SELECT
    'Bob',
    'Brown',
    'bob.brown@edu.com',
    '77053334455',
    '1991-08-22',
    'male',
    id
FROM student_group
WHERE name = 'MATH201';

INSERT INTO student (
    first_name,
    last_name,
    email,
    phone_number,
    date_of_birth,
    gender,
    group_id
)
SELECT
    'Charlie',
    'Wilson',
    'charlie.wilson@edu.com',
    '77054445566',
    '1993-03-10',
    'male',
    id
FROM student_group
WHERE name = 'CS101';

INSERT INTO student (
    first_name,
    last_name,
    email,
    phone_number,
    date_of_birth,
    gender,
    group_id
)
SELECT
    'Diana',
    'Prince',
    'diana.prince@edu.com',
    '77055556677',
    '1992-11-30',
    'female',
    id
FROM student_group
WHERE name = 'CS102';

INSERT INTO schedule (subject_name,
                      day_of_week,
                      time_start,
                      time_end,
                      group_id)
SELECT
    'Data Structures',
    2,
    TIMESTAMPTZ '2026-02-11 10:00',
    TIMESTAMPTZ '2026-02-11 11:30',
    sg.id
FROM student_group sg
WHERE sg.name = 'CS101';

INSERT INTO schedule (subject_name,
                      day_of_week,
                      time_start,
                      time_end,
                      group_id)
SELECT
    'Algorithms',
    3,
    TIMESTAMPTZ '2026-02-12 14:00',
    TIMESTAMPTZ '2026-02-12 15:30',
    sg.id
FROM student_group sg
WHERE sg.name = 'CS102';

INSERT INTO schedule (subject_name,
                      day_of_week,
                      time_start,
                      time_end,
                      group_id)
SELECT
    'Calculus',
    1,
    TIMESTAMPTZ '2026-02-10 08:00',
    TIMESTAMPTZ '2026-02-10 09:30',
    sg.id
FROM student_group sg
WHERE sg.name = 'MATH201';

INSERT INTO schedule (subject_name,
                      day_of_week,
                      time_start,
                      time_end,
                      group_id)
SELECT
    'Linear Algebra',
    4,
    TIMESTAMPTZ '2026-02-13 10:00',
    TIMESTAMPTZ '2026-02-13 11:30',
    sg.id
FROM student_group sg
WHERE sg.name = 'MATH201';