-- Initialize Kanban database
-- This script runs automatically when PostgreSQL container starts

-- Create tasks table
CREATE TABLE IF NOT EXISTS tasks (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(20) DEFAULT 'todo' CHECK (status IN ('todo', 'doing', 'done')),
    "order" INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index for faster status queries
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_order ON tasks("order");

-- Insert sample tasks for demo
INSERT INTO tasks (title, description, status, "order") VALUES
    ('Design UI mockups', 'Create wireframes and high-fidelity mockups for the new feature', 'done', 1),
    ('Set up project structure', 'Initialize the repository with proper folder structure and configs', 'done', 2),
    ('Implement authentication', 'Add JWT-based authentication with refresh tokens', 'doing', 1),
    ('Create API documentation', 'Write OpenAPI/Swagger docs for all endpoints', 'doing', 2),
    ('Write unit tests', 'Add comprehensive test coverage for core modules', 'todo', 1),
    ('Performance optimization', 'Profile and optimize database queries', 'todo', 2),
    ('Deploy to production', 'Set up CI/CD pipeline and deploy to cloud', 'todo', 3);
