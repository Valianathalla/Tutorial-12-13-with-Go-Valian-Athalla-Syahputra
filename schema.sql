-- Creates the database and tables for school-app.
-- Import this file in phpMyAdmin (Import tab) one time.

CREATE DATABASE IF NOT EXISTS db_school CHARACTER SET utf8mb4;
USE db_school;

CREATE TABLE majors (
    id   INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE
);

INSERT INTO majors (name) VALUES
    ('Informatics'), ('Information Systems'), ('Computer Science');

-- major_id points to majors.id. MySQL refuses a major that does not exist.
CREATE TABLE students (
    id       INT AUTO_INCREMENT PRIMARY KEY,
    nim      VARCHAR(20)  NOT NULL,
    name     VARCHAR(100) NOT NULL,
    major_id INT NOT NULL,
    FOREIGN KEY (major_id) REFERENCES majors(id) ON DELETE RESTRICT
);

INSERT INTO students (nim, name, major_id) VALUES
    ('2301001', 'Andi Pratama', 1),
    ('2301002', 'Siti Rahma', 2),
    ('2301003', 'Budi Santoso', 1),
    ('2301004', 'Dewi Lestari', 3);

-- password stores a bcrypt hash, not the real password.
CREATE TABLE users (
    id       INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50)  NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role     ENUM('admin', 'staff') NOT NULL DEFAULT 'staff'
);
