-- Session 12/13 database setup for XAMPP MariaDB/MySQL.
-- WARNING: TRUNCATE removes existing student records. Back up your database first.
CREATE DATABASE IF NOT EXISTS db_school CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE db_school;

CREATE TABLE IF NOT EXISTS majors (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE
) ENGINE=InnoDB;

INSERT IGNORE INTO majors (name) VALUES
('Informatics'), ('Information Systems'), ('Computer Science');

-- Fresh project schema. If an older students table exists, back it up and migrate it manually.
CREATE TABLE IF NOT EXISTS students (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nim VARCHAR(30) NOT NULL,
    name VARCHAR(100) NOT NULL,
    major_id INT NOT NULL,
    CONSTRAINT fk_students_major FOREIGN KEY (major_id)
        REFERENCES majors(id) ON DELETE RESTRICT
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role ENUM('admin', 'staff') NOT NULL DEFAULT 'staff'
) ENGINE=InnoDB;

-- Seed sample students only when the table is empty.
INSERT INTO students (nim, name, major_id)
SELECT * FROM (
    SELECT '2301001', 'Andi Pratama', 1 UNION ALL
    SELECT '2301002', 'Siti Rahma', 2 UNION ALL
    SELECT '2301003', 'Budi Santoso', 1 UNION ALL
    SELECT '2301004', 'Dewi Lestari', 3
) AS sample
WHERE NOT EXISTS (SELECT 1 FROM students);
