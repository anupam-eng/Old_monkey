# OLD-MONKEY MCP Server 

 OLD-MONKEY MCP Server 。

## 

### 1. 

```bash
#  - 
python main.py

# 
python main.py --check-only

# 
python main.py --verbose
```

### 2. 

```bash
# 
export OLD_MONKEY_BASE_URL="http://localhost:8080/api/v1"
export OLD_MONKEY_API_KEY="your_api_key_here"

#  .env 
echo "OLD_MONKEY_BASE_URL=http://localhost:8080/api/v1" > .env
echo "OLD_MONKEY_API_KEY=your_api_key_here" >> .env
```

## MCP 

 MCP ：

### 

#### 
```json
{
  "tool": "create_tenant",
  "arguments": {
    "name": "",
    "description": "",
    "business": "technology",
    "retriever_engines": {
      "engines": [
        {"retriever_type": "keywords", "retriever_engine_type": "postgres"},
        {"retriever_type": "vector", "retriever_engine_type": "postgres"}
      ]
    }
  }
}
```

#### 
```json
{
  "tool": "list_tenants",
  "arguments": {}
}
```

### 

#### 
```json
{
  "tool": "create_knowledge_base",
  "arguments": {
    "name": "",
    "description": "",
    "embedding_model_id": "text-embedding-ada-002",
    "summary_model_id": "gpt-3.5-turbo"
  }
}
```

#### 
```json
{
  "tool": "list_knowledge_bases",
  "arguments": {}
}
```

#### 
```json
{
  "tool": "get_knowledge_base",
  "arguments": {
    "kb_id": "kb_123456"
  }
}
```

#### 
```json
{
  "tool": "hybrid_search",
  "arguments": {
    "kb_id": "kb_123456",
    "query": "API",
    "vector_threshold": 0.7,
    "keyword_threshold": 0.5,
    "match_count": 10
  }
}
```

### 

#### URL
```json
{
  "tool": "create_knowledge_from_url",
  "arguments": {
    "kb_id": "kb_123456",
    "url": "https://docs.example.com/api-guide",
    "enable_multimodel": true
  }
}
```

#### 
```json
{
  "tool": "list_knowledge",
  "arguments": {
    "kb_id": "kb_123456",
    "page": 1,
    "page_size": 20
  }
}
```

#### 
```json
{
  "tool": "get_knowledge",
  "arguments": {
    "knowledge_id": "know_789012"
  }
}
```

### 

#### 
```json
{
  "tool": "create_model",
  "arguments": {
    "name": "GPT-4 Chat Model",
    "type": "KnowledgeQA",
    "source": "openai",
    "description": "OpenAI GPT-4 ",
    "base_url": "https://api.openai.com/v1",
    "api_key": "sk-...",
    "is_default": true
  }
}
```

#### 
```json
{
  "tool": "list_models",
  "arguments": {}
}
```

### 

#### 
```json
{
  "tool": "create_session",
  "arguments": {
    "kb_id": "kb_123456",
    "max_rounds": 10,
    "enable_rewrite": true,
    "fallback_response": "，。",
    "summary_model_id": "gpt-3.5-turbo"
  }
}
```

#### 
```json
{
  "tool": "get_session",
  "arguments": {
    "session_id": "sess_345678"
  }
}
```

#### 
```json
{
  "tool": "list_sessions",
  "arguments": {
    "page": 1,
    "page_size": 10
  }
}
```

### 

#### 
```json
{
  "tool": "chat",
  "arguments": {
    "session_id": "sess_345678",
    "query": ""
  }
}
```

### 

#### 
```json
{
  "tool": "list_chunks",
  "arguments": {
    "knowledge_id": "know_789012",
    "page": 1,
    "page_size": 50
  }
}
```

#### 
```json
{
  "tool": "delete_chunk",
  "arguments": {
    "knowledge_id": "know_789012",
    "chunk_id": "chunk_456789"
  }
}
```

## 

### ：

```bash
# 1. 
python main.py --verbose

# 2.  MCP ：
```

####  1: 
```json
{
  "tool": "create_tenant",
  "arguments": {
    "name": "",
    "description": "",
    "business": "technology"
  }
}
```

####  2: 
```json
{
  "tool": "create_knowledge_base",
  "arguments": {
    "name": "API",
    "description": "API"
  }
}
```

####  3: 
```json
{
  "tool": "create_knowledge_from_url",
  "arguments": {
    "kb_id": "ID",
    "url": "https://docs.company.com/api",
    "enable_multimodel": true
  }
}
```

####  4: 
```json
{
  "tool": "create_session",
  "arguments": {
    "kb_id": "ID",
    "max_rounds": 5,
    "enable_rewrite": true
  }
}
```

####  5: 
```json
{
  "tool": "chat",
  "arguments": {
    "session_id": "ID",
    "query": "API？"
  }
}
```

## 

### 

#### 1. 
```json
{
  "error": "Connection refused",
  "solution": " OLD_MONKEY_BASE_URL ，"
}
```

#### 2. 
```json
{
  "error": "Unauthorized",
  "solution": " OLD_MONKEY_API_KEY "
}
```

#### 3. 
```json
{
  "error": "Knowledge base not found",
  "solution": "ID，"
}
```

## 

### 
```json
{
  "tool": "hybrid_search",
  "arguments": {
    "kb_id": "kb_123456",
    "query": "",
    "vector_threshold": 0.8,
    "keyword_threshold": 0.6,
    "match_count": 15
  }
}
```

### 
```json
{
  "tool": "create_session",
  "arguments": {
    "kb_id": "kb_123456",
    "max_rounds": 20,
    "enable_rewrite": true,
    "fallback_response": "，。。"
  }
}
```

## 

1. ****: 
2. ****: 
3. ****: 
4. ****:  `--verbose` 

## 

###  Claude Desktop 
 Claude Desktop ：
```json
{
  "mcpServers": {
    "old-monkey": {
      "command": "python",
      "args": ["path/to/main.py"],
      "env": {
        "OLD_MONKEY_BASE_URL": "http://localhost:8080/api/v1",
        "OLD_MONKEY_API_KEY": "your_api_key"
      }
    }
  }
}
```

: https://github.com/NannaOlympicBroadcast/OLD-MONKEYMCP

###  MCP 
，。

## 

：
1.  `python main.py --check-only` 
2.  `python main.py --verbose` 
3.  OLD-MONKEY 
4. 