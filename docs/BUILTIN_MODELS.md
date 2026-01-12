# Built-in Models Management Guide

## Overview

Built-in models are system-level model configurations that are visible to all tenants. They provide default model settings that all users can access without individual configuration.

## Built-in Model Features

- **Visible to all tenants**: Built-in models are available to all tenants without additional setup
- **Security protection**: Sensitive information (API Key, Base URL) is hidden from users
- **Read-only protection**: Built-in models cannot be edited or deleted by users
- **Unified management**: Managed by system administrators for consistent configuration

## How to Add Built-in Models

Built-in models are added directly to the database. Follow these steps:

### 1. Prepare Model Data

Gather the following information for your model:
- Model name (display name)
- Model ID (from the provider)
- Provider type (ollama, openai, etc.)
- API Base URL
- API Key (if required)
- Model capabilities (chat, embedding, rerank)

### 2. Insert via Database

**PostgreSQL:**
```sql
INSERT INTO models (
    name,
    model_id,
    provider,
    base_url,
    api_key,
    is_builtin,
    capabilities,
    created_at,
    updated_at
) VALUES (
    'GPT-4',
    'gpt-4',
    'openai',
    'https://api.openai.com/v1',
    'sk-your-api-key',
    true,
    '["chat"]',
    NOW(),
    NOW()
);
```

### 3. Verify Configuration

After adding, verify the model appears in the Web UI under model selection dropdowns.

## Model Provider Types

| Provider | Description | Base URL Example |
|----------|-------------|------------------|
| `ollama` | Local Ollama models | `http://localhost:11434` |
| `openai` | OpenAI API | `https://api.openai.com/v1` |
| `azure` | Azure OpenAI | `https://your-resource.openai.azure.com` |
| `custom` | Custom OpenAI-compatible API | Your API endpoint |

## Model Capabilities

- `chat` - Text generation / conversation
- `embedding` - Vector embeddings for semantic search
- `rerank` - Reranking retrieved passages

## Security Considerations

- Store API keys securely
- Use environment variables for sensitive values
- Rotate API keys regularly
- Use minimal required permissions

## Troubleshooting

### Model not appearing?
1. Check `is_builtin` is set to `true`
2. Verify database connection
3. Restart the backend service

### API errors?
1. Verify API key is valid
2. Check base URL is correct
3. Confirm model ID matches provider's naming
