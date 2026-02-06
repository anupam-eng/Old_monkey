-- Create knowledge_base_access table for role-based access control
-- This table stores which users (by email) have access to which knowledge bases

CREATE TABLE IF NOT EXISTS knowledge_base_access (
    id SERIAL PRIMARY KEY,
    knowledge_base_id VARCHAR(36) NOT NULL,
    user_email VARCHAR(255) NOT NULL,
    access_level VARCHAR(20) NOT NULL DEFAULT 'viewer',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_kb_access_kb FOREIGN KEY (knowledge_base_id) REFERENCES knowledge_bases(id) ON DELETE CASCADE,
    CONSTRAINT unique_kb_access UNIQUE(knowledge_base_id, user_email)
);

-- Access levels:
-- 'owner' - Full control (edit KB, delete KB, manage access, upload documents)
-- 'editor' - Can upload and edit documents
-- 'viewer' - Read-only access (can view and search documents)

CREATE INDEX IF NOT EXISTS idx_kb_access_kb_id ON knowledge_base_access(knowledge_base_id);
CREATE INDEX IF NOT EXISTS idx_kb_access_email ON knowledge_base_access(user_email);
CREATE INDEX IF NOT EXISTS idx_kb_access_level ON knowledge_base_access(access_level);

COMMENT ON TABLE knowledge_base_access IS 'Stores user access permissions for knowledge bases';
COMMENT ON COLUMN knowledge_base_access.access_level IS 'Access level: owner, editor, or viewer';
