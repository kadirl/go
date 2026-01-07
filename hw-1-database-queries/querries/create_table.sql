CREATE TABLE faculty (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE student_group (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    faculty_id INTEGER REFERENCES faculty (id)
);

CREATE TABLE student (
    id SERIAL PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    email TEXT,
    phone_number TEXT,
    group_id INTEGER REFERENCES student_group(id)
);

CREATE TABLE schedule (
    id SERIAL PRIMARY KEY,
    subject_name TEXT NOT NULL,
    day_of_week INTEGER CHECK (day_of_week BETWEEN 1 AND 7),
    time_start TIMESTAMPTZ,
    time_end TIMESTAMPTZ,
    group_id INTEGER REFERENCES student_group(id),
    faculty_id INTEGER REFERENCES faculty (id),

    CHECK (time_end > time_start),
    CHECK (group_id IS NOT NULL OR faculty_id IS NOT NULL)
);
