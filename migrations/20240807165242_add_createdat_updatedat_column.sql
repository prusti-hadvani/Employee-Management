-- +goose Up
ALTER TABLE employees
 ADD COLUMN created_at timestamp,
 ADD COLUMN updated_at timestamp;

-- +goose Down
ALTER TABLE employees 
DROP COLUMN updated_at,
DROP COLUMN created_at;
