# OLD-MONKEY MCP Server 

## 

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

：

####  1:  ()
```bash
python main.py
```

####  2: 
```bash
python run_server.py
```

####  3: 
```bash
python old_monkey_mcp_server.py
```

####  4:  Python 
```bash
python -m old_monkey_mcp_server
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
# 
python setup.py sdist bdist_wheel

#  build 
pip install build
python -m build
```

## 

 `main.py` ：

```bash
python main.py --help                 # 
python main.py --check-only           # 
python main.py --verbose              # 
python main.py --version              # 
```

## 

：
```bash
python main.py --check-only
```

：
- OLD-MONKEY API  URL 
- API 
- 

## 

### 1. 
 `ImportError`，：
- ：`pip install -r requirements.txt`
- Python （ 3.10+）
- 

### 2. 
 OLD-MONKEY API：
-  `OLD_MONKEY_BASE_URL` 
-  OLD-MONKEY 
- 

### 3. 
：
-  `OLD_MONKEY_API_KEY` 
-  API 
- 

## 

### 
```
OLD-MONKEYMCP/
├── __init__.py              # 
├── main.py                  # 
├── run_server.py           # 
├── old_monkey_mcp_server.py   # MCP 
├── requirements.txt        # 
├── setup.py               # 
├── MANIFEST.in            # 
├── LICENSE                # 
├── README.md              # 
└── INSTALL.md             # 
```

### 
1.  `OldMonkeyClient`  API 
2.  `handle_list_tools()` 
3.  `handle_call_tool()` 
4. 

### 
```bash
# 
python test_imports.py

# 
python main.py --check-only

# 
python main.py --verbose
```

## 

### Docker 
 `Dockerfile`：
```dockerfile
FROM python:3.11-slim

WORKDIR /app
COPY requirements.txt .
RUN pip install -r requirements.txt

COPY . .
RUN pip install -e .

ENV OLD_MONKEY_BASE_URL=http://localhost:8080/api/v1
EXPOSE 8000

CMD ["old-monkey-mcp-server"]
```

### 
 systemd  `/etc/systemd/system/old-monkey-mcp.service`：
```ini
[Unit]
Description=OLD-MONKEY MCP Server
After=network.target

[Service]
Type=simple
User=old-monkey
WorkingDirectory=/opt/old-monkey-mcp
Environment=OLD_MONKEY_BASE_URL=http://localhost:8080/api/v1
Environment=OLD_MONKEY_API_KEY=your_api_key
ExecStart=/usr/local/bin/old-monkey-mcp-server
Restart=always

[Install]
WantedBy=multi-user.target
```

：
```bash
sudo systemctl enable old-monkey-mcp
sudo systemctl start old-monkey-mcp
```

## 

，：
1. 
2. 
3. 
4.  Issue : https://github.com/NannaOlympicBroadcast/OLD-MONKEYMCP/issues