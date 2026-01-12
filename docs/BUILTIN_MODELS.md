# Built-in Models Management Guide

## Overview

Built-in models are system-level model configurations that are visible to all tenants but with sensitive information hidden. They cannot be edited or deleted by regular users. Built-in models provide default model configurations to ensure all tenants can use unified model services.

## Built-in Model Features

- **Visible to All Tenants**: Built-in models are visible to all tenants without separate configuration
- **Security Protection**: Sensitive information (API Key, Base URL) is hidden from view
- **Read-Only Protection**: Built-in models cannot be edited or deleted, only set as default
- **Unified Management**: Maintained by system administrators for consistent and secure configuration

## How to Add Built-in Models

Built-in models need to be inserted directly into the database. Follow these steps:

### 1. Prepare Model Data

First, gather the model configuration information:
- Model name
- Model type (LLM, Embedding, Rerank)
- API endpoint (if external)
- API key (if required)
- Model-specific settings

### 2. Database Insertion

Connect to your database and insert the model:

**PostgreSQL:**
```sql
INSERT INTO models (
    name,
    type,
    provider,
    base_url,
    api_key,
    is_builtin,
    created_at,
    updated_at
) VALUES (
    'gpt-4',
    'llm',
    'openai',
    'https://api.openai.com/v1',
    'your-api-key-here',
    true,
    NOW(),
    NOW()
);
```

### 3. Verify the Model

After insertion, the model should appear in the Web UI model selection dropdown for all tenants.

## Model Types

| Type | Description | Use Case |
|------|-------------|----------|
| `llm` | Large Language Model | Chat/generation |
| `embedding` | Embedding Model | Vector conversion |
| `rerank` | Reranking Model | Result reordering |

## Local vs API Models

### Local Models (via Ollama)
- No API key needed
- Set `base_url` to Ollama endpoint
- Model name should match Ollama model name

### External API Models
- Requires valid API key
- Set appropriate `base_url` for provider
- Ensure network connectivity

## Security Considerations

1. **API Keys**: Store securely, use environment variables when possible
2. **Access Control**: Only admins should manage built-in models
3. **Audit**: Log model usage for compliance

## Troubleshooting

### Model not appearing?
- Check `is_builtin = true` in database
- Restart backend service
- Clear browser cache

### Model connection errors?
- Verify `base_url` is correct
- Check API key validity
- Test network connectivity to provider

### Rate limiting?
- Reduce `CONCURRENCY_POOL_SIZE` in `.env`
- Consider using multiple API keys
- Implement request queuing
