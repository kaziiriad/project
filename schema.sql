-- Clean up: Drop tables if they exist to start fresh
DROP TABLE IF EXISTS slots CASCADE;
DROP TABLE IF EXISTS enrollments CASCADE;
DROP TABLE IF EXISTS students CASCADE;
DROP TABLE IF EXISTS courses CASCADE;
DROP TABLE IF EXISTS professors CASCADE;
DROP TABLE IF EXISTS rooms CASCADE;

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