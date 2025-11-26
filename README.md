# Teacher-Student Room Allocation

This system is used to reschedule teachers' scheduled room based on the following condition:

- Room capacity is sufficient. Count of desired course's student should not have to be more than the available room's capacity
- There should be no overlap with another teacher's schedule
- There should be no overlap with another student's schedule
- Desired room has to be available

# Solution

To get started with the solution we started to prepopulate the database with Professor, Student, Course, Schedule etc. data.

Here are the following schema:
```sql

-- 1. PROFESSORS
CREATE TABLE professors (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    department VARCHAR(50) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL
);

-- 2. STUDENTS
CREATE TABLE students (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    department VARCHAR(50),
    email VARCHAR(100) UNIQUE NOT NULL
);

-- 3. COURSES
-- We use 'code' (e.g., CSE101) as the Primary Key
CREATE TABLE courses (
    code VARCHAR(20) PRIMARY KEY, 
    name VARCHAR(100) NOT NULL,
    department VARCHAR(50)
);

-- 4. ROOMS
-- (Optional but recommended for your allocation logic later)
CREATE TABLE rooms (
    room_no VARCHAR(20) PRIMARY KEY,
    capacity INTEGER NOT NULL DEFAULT 40,
    has_projector BOOLEAN DEFAULT TRUE
);

-- 5. ENROLLMENTS
-- Links Students <-> Courses (Many-to-Many)
CREATE TABLE enrollments (
    id SERIAL PRIMARY KEY,
    student_id INTEGER REFERENCES students(id) ON DELETE CASCADE,
    course_code VARCHAR(20) REFERENCES courses(code) ON DELETE CASCADE,
    enrolled_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Constraint: A student cannot take the same course twice
    UNIQUE(student_id, course_code) 
);

-- 6. SLOTS (The Schedule)
-- Links Room, Course, and Professor
CREATE TABLE slots (
    id SERIAL PRIMARY KEY,
    
    -- Relationships
    room_no VARCHAR(20), -- In a strict DB, you would add: REFERENCES rooms(room_no)
    course_code VARCHAR(20) REFERENCES courses(code) ON DELETE CASCADE,
    professor_id INTEGER REFERENCES professors(id) ON DELETE CASCADE,
    
    -- Metadata
    student_count INTEGER DEFAULT 0,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    
    -- Constraint: End time must be after Start time
    CHECK (end_time > start_time)
);
```

For api we have implemented 2 endpoints:
- `/professors/:id/schedule`: Get professor's schedule
- `/slots/:id/reschedule`: Re-schedule slot

# Setup

To setup the application we have used Docker and Docker Compose orchestrate multiple services for the application.

Run the application using following command on terminal:
```bash
$ docker-compose up --build -d
```
