-- +goose Up

CREATE TABLE IF NOT EXISTS departments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    parent_id INT REFERENCES departments(id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_departments_root_name_unique
ON departments (LOWER(name))
WHERE parent_id IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_departments_parent_name_unique
ON departments (parent_id, LOWER(name))
WHERE parent_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS employees (
    id SERIAL PRIMARY KEY,
    department_id INT NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    full_name VARCHAR(200) NOT NULL,
    position VARCHAR(200) NOT NULL,
    hired_at DATE,
    created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_employees_department_id
ON employees(department_id);

-- +goose Down

DROP TABLE IF EXISTS employees;
DROP TABLE IF EXISTS departments;
