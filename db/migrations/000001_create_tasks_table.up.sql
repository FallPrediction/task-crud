CREATE TABLE IF NOT EXISTS tasks (
	id SERIAL PRIMARY KEY,
	name VARCHAR(255) NOT NULL,
	status smallint NOT NULL
);
COMMENT ON COLUMN tasks.name IS 'task name';
COMMENT ON COLUMN tasks.status IS '0 represents an incomplete task, 1 represents a completed task';
