-- Remove default_kb_config column from tenants table
ALTER TABLE tenants DROP COLUMN IF EXISTS default_kb_config;
