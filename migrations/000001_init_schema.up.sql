DROP TABLE IF EXISTS tasks;
/*
-- Если есть миграции, надо удалить DROP выше
*/
CREATE TABLE tasks (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

INSERT INTO tasks (title, description, completed) VALUES
    ('Learn GO', 'Description of first todo', true),
    ('Learn GO REST API', 'Description of second todo', false),
    ('Release this', 'Add . to Github', false);