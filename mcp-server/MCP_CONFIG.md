#  uv  OLD-MONKEY MCP 

> `uv`pythonMCP。

## 1.  uv

```bash
# macOS/Linux
curl -LsSf https://astral.sh/uv/install.sh | sh

#  Homebrew (macOS)
brew install uv

# Windows
powershell -ExecutionPolicy ByPass -c "irm https://astral.sh/uv/install.ps1 | iex"
```

## 2. MCP 

### Claude Desktop 

 Claude Desktop :

```json
{
  "mcpServers": {
    "old-monkey": {
      "args": [
        "--directory",
        "/path/OLD-MONKEY/mcp-server",
        "run",
        "run_server.py"
      ],
      "command": "uv",
      "env": {
        "OLD_MONKEY_API_KEY": "your_api_key_here",
        "OLD_MONKEY_BASE_URL": "http://localhost:8080/api/v1"
      }
    }
  }
}
```

### Cursor 

 Cursor ， MCP  ( `~/.cursor/mcp-config.json`):

```json
{
  "mcpServers": {
    "old-monkey": {
      "command": "uv",
      "args": [
        "--directory",
        "/path/OLD-MONKEY/mcp-server",
        "run",
        "run_server.py"
      ],
      "env": {
        "OLD_MONKEY_API_KEY": "your_api_key_here",
        "OLD_MONKEY_BASE_URL": "http://localhost:8080/api/v1"
      }
    }
  }
}
```

### KiloCode 

 KiloCode  MCP ，:

```json
{
  "mcpServers": {
    "old-monkey": {
      "command": "uv",
      "args": [
        "--directory",
        "/path/OLD-MONKEY/mcp-server",
        "run",
        "run_server.py"
      ],
      "env": {
        "OLD_MONKEY_API_KEY": "your_api_key_here",
        "OLD_MONKEY_BASE_URL": "http://localhost:8080/api/v1"
      }
    }
  }
}
```

###  MCP 

 MCP :

```json
{
  "mcpServers": {
    "old-monkey": {
      "command": "uv",
      "args": [
        "--directory",
        "/path/OLD-MONKEY/mcp-server",
        "run",
        "run_server.py"
      ],
      "env": {
        "OLD_MONKEY_API_KEY": "your_api_key_here",
        "OLD_MONKEY_BASE_URL": "http://localhost:8080/api/v1"
      }
    }
  }
}
```
