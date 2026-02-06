-- Add default_kb_config column to tenants table
-- This column stores tenant-level default knowledge base configuration
-- that will be inherited by newly created knowledge bases

ALTER TABLE tenants ADD COLUMN IF NOT EXISTS default_kb_config JSONB;

COMMENT ON COLUMN tenants.default_kb_config IS 'Default knowledge base configuration for this tenant (chunking, VLM, storage, etc.)';
