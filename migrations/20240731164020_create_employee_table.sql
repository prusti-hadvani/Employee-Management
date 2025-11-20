-- +goose Up
CREATE TABLE employees (
    id varchar(20) PRIMARY KEY,
    name varchar(255) NOT NULL,
    phone integer NOT NULL,
    department varchar(255),
    post varchar(255),
    salary integer
);
-- +goose Down
DROP TABLE employees;