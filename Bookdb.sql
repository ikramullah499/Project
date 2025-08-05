SELECT * FROM books;
CREATE TABLE books (
    Id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    Author VARCHAR(255) NOT NULL,
    Year INT NOT NULL
);
INSERT INTO books (title, author, year) VALUES
('Current Affairs', 'Ikram Rabbani', 2024),
('Mechanical Vibration', 'Daniyal Worth', 2019),
('Thermodynamics', 'Lizaa', 2020),
('Internal Combustion Engine', 'Dorth Wollake', 2018),
('Clean Code', 'Robert C. Martin', 2008),
('The Go Programming Language', 'Alan A. A. Donovan', 2015),
('Design Patterns', 'Erich Gamma', 1994);