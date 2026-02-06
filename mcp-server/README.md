# OLD-MONKEY MCP Server

 Model Context Protocol (MCP) ， OLD-MONKEY  API 。

## 

>  [MCP](./MCP_CONFIG.md)，。

### 1. 
```bash
pip install -r requirements.txt
```

### 2. 
```bash
# Linux/macOS
export OLD_MONKEY_BASE_URL="http://localhost:8080/api/v1"
export OLD_MONKEY_API_KEY="your_api_key_here"

# Windows PowerShell
$env:OLD_MONKEY_BASE_URL="http://localhost:8080/api/v1"
$env:OLD_MONKEY_API_KEY="your_api_key_here"

# Windows CMD
set OLD_MONKEY_BASE_URL=http://localhost:8080/api/v1
set OLD_MONKEY_API_KEY=your_api_key_here
```

### 3. 

** - ：**
```bash
python main.py
```

**：**
```bash
# 
python run_server.py

# 
python run.py

# 
python old_monkey_mcp_server.py

#  Python 
python -m old_monkey_mcp_server
```

### 4. 
```bash
python main.py --help                 # 
python main.py --check-only           # 
python main.py --verbose              # 
python main.py --version              # 
```

##  Python 

### 
```bash
pip install -e .
```

：
```bash
old-monkey-mcp-server
# 
old-monkey-server
```

### 
```bash
pip install .
```

### 
```bash
#  setuptools
python setup.py sdist bdist_wheel

# 
pip install build
python -m build
```

## 

：
```bash
python test_module.py
```

## 

 MCP ：

### 
- `create_tenant` - 
- `list_tenants` - 

### 
- `create_knowledge_base` - 
- `list_knowledge_bases` - 
- `get_knowledge_base` - 
- `delete_knowledge_base` - 
- `hybrid_search` - 

### 
- `create_knowledge_from_url` -  URL 
- `list_knowledge` - 
- `get_knowledge` - 
- `delete_knowledge` - 

### 
- `create_model` - 
- `list_models` - 
- `get_model` - 

### 
- `create_session` - 
- `get_session` - 
- `list_sessions` - 
- `delete_session` - 

### 
- `chat` - 

### 
- `list_chunks` - 
- `delete_chunk` - 

## 

，：
1. 
2. Python （ 3.10+）
3. （ `mcp.py` ）

## 

<img width="950" height="2063" alt="118d078426f42f3d4983c13386085d7f" src="https://github.com/user-attachments/assets/09111ec8-0489-415c-969d-aa3835778e14" />