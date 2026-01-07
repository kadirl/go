ALTER TABLE student
ADD COLUMN date_of_birth DATE;

ALTER TABLE student
ADD COLUMN gender TEXT CHECK (gender IN ('male', 'female'));

ALTER TABLE student
ADD COLUMN faculty_id INTEGER REFERENCES faculty(id);

ALTER TABLE student
DROP COLUMN faculty_id;