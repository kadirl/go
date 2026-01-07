ALTER TABLE student
ADD COLUMN date_of_birth DATE;

ALTER TABLE student
ADD COLUMN gender TEXT;

ALTER TABLE student
ADD COLUMN faculty_id SERIAL REFERENCES faculty(id);

ALTER TABLE student
DROP COLUMN faculty_id;