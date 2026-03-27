<p align="center"><p align="center"><p align="center">

  <img src="./docs/images/logo.png" alt="OLD-MONK Logo" height="120"/>

</p>  <img src="./docs/images/logo.png" alt="OLD-MONK Logo" height="120"/>  <picture>



<p align="center"></p>    <img src="./docs/images/logo.png" alt="OLD-MONK Logo" height="120"/>

  <a href="./LICENSE">

    <img src="https://img.shields.io/badge/License-MIT-blue" alt="License">  </picture>

  </a>

  <a href="./CHANGELOG.md"><p align="center"></p>

    <img alt="Version" src="https://img.shields.io/badge/version-0.2.6-green">

  </a>  <a href="./LICENSE">

</p>

    <img src="https://img.shields.io/badge/License-MIT-blue" alt="License"><p align="center">

# OLD-MONKEY (formerly OLD-MONK)

OLD-MONKEY is a self-hosted RAG (Retrieval-Augmented Generation) framework designed for document understanding and Q&A.

## 🚀 Development Setup (Run Everything)

Follow these steps to run the backend and frontend locally with Docker infrastructure.

### Prerequisites
- Docker Desktop (must be running)
- Go 1.22+
- Node.js & npm
- **Important:** Ensure port `5432` is free. If you have a local PostgreSQL service running, stop it:
  ```bash
  # macOS
  brew services stop postgresql
  # Linux
  sudo service postgresql stop
  ```

### 1. Start Infrastructure
Start all required services (Postgres, Redis, DocReader, etc.) in Docker:
```bash
make dev-start
```

### 2. Start Backend
Open a new terminal and run:
```bash
make dev-app
```
*The backend API will run at http://localhost:8080*

### 3. Start Frontend
Open a new terminal and run:
```bash
make dev-frontend
```
*The frontend UI will run at http://localhost:5173*

---

## Quick Start (Production/Docker Only)

  </a>  <picture>

> **Based on [Tencent/OLD-MONK](https://github.com/Tencent/OLD-MONK)** - See [CREDITS.md](CREDITS.md) for attribution.

  <a href="./CHANGELOG.md">    <a href="https://trendshift.io/repositories/15289" target="_blank">

**OLD-MONK** is a self-hosted RAG (Retrieval-Augmented Generation) framework that turns your documents into an intelligent Q&A system. Upload PDFs, Word docs, or text files, and ask questions — get answers grounded in YOUR knowledge, not random internet data.

    <img alt="Version" src="https://img.shields.io/badge/version-0.2.6-green">      <img src="https://trendshift.io/api/badge/repositories/15289" alt="Tencent%2FOLD-MONK | Trendshift" style="width: 250px; height: 55px;" width="250" height="55"/>

---

  </a>    </a>

## What Can You Do With It?

</p>  </picture>

- **Ask questions about your documents** → Get answers with citations

- **Build a personal knowledge base** → Study notes, manuals, policies, research papers</p>

- **Run an AI assistant privately** → No data leaves your machine

- **Use Agent mode** → The AI can search across multiple knowledge bases and use tools# OLD-MONK - Your Private AI Document Assistant<p align="center">

- **Connect external tools via MCP** → Extend capabilities with external services

    <a href="https://old-monk.weixin.qq.com" target="_blank">

---

**OLD-MONK** is a self-hosted RAG (Retrieval-Augmented Generation) framework that turns your documents into an intelligent Q&A system. Upload PDFs, Word docs, or text files, and ask questions — get answers grounded in YOUR knowledge, not random internet data.        <img alt="" src="https://img.shields.io/badge/-OLD-MONK-4e6b99">

## Quick Start (5 Minutes)

    </a>

### Prerequisites

---    <a href="https://chatbot.weixin.qq.com" target="_blank">

Make sure you have installed:

- [Docker](https://www.docker.com/products/docker-desktop/) (includes Docker Compose)        <img alt="" src="https://img.shields.io/badge/-5ac725">

- [Ollama](https://ollama.ai/) (for local LLM inference) - *optional but recommended*

## What Can You Do With It?    </a>

### Step 1: Setup Environment

    <a href="https://github.com/Tencent/OLD-MONK/blob/main/LICENSE">

```bash

# Navigate to the project folder- **Ask questions about your documents** → Get answers with citations        <img src="https://img.shields.io/badge/License-MIT-ffffff?labelColor=d4eaf7&color=2e6cc4" alt="License">

cd OLD-MONK

- **Build a personal knowledge base** → Study notes, manuals, policies, research papers    </a>

# Copy the example environment file

cp .env.example .env- **Run an AI assistant privately** → No data leaves your machine    <a href="./CHANGELOG.md">

```

- **Use Agent mode** → The AI can search across multiple knowledge bases and use tools        <img alt="Version" src="https://img.shields.io/badge/version-0.2.6-2e6cc4?labelColor=d4eaf7">

### Step 2: Start Ollama (for local AI models)

- **Connect external tools via MCP** → Extend capabilities with external services    </a>

If you want to use local models (recommended for privacy):

</p>

```bash

# Install Ollama from https://ollama.ai/ then:---

ollama serve &

<p align="center">

# Pull a small chat model

ollama pull qwen3:0.6b## Quick Start (5 Minutes)| <b>English</b> | <a href="./README_CN.md"><b></b></a> | <a href="./README_JA.md"><b></b></a> |



# Pull an embedding model</p>

ollama pull nomic-embed-text:latest

```### Prerequisites



### Step 3: Start OLD-MONK<p align="center">



```bashMake sure you have installed:  <h4 align="center">

# Start all services

./scripts/start_all.sh- [Docker](https://www.docker.com/products/docker-desktop/) (includes Docker Compose)



# OR use make- [Ollama](https://ollama.ai/) (for local LLM inference) - *optional but recommended*  [Overview](#-overview) • [Architecture](#-architecture) • [Key Features](#-key-features) • [Getting Started](#-getting-started) • [API Reference](#-api-reference) • [Developer Guide](#-developer-guide)

make start-all

```  



### Step 4: Open the Web UI### Step 1: Setup Environment  </h4>



Open your browser and go to: **http://localhost**</p>



1. **Register** a new account (first user becomes admin)```bash

2. **Create a Knowledge Base** (Document type)

3. **Upload your files** (PDF, Word, TXT, Markdown)# Navigate to the project folder# 💡 OLD-MONK - LLM-Powered Document Understanding & Retrieval Framework

4. **Start chatting** and ask questions about your documents!

cd OLD-MONK

---

## 📌 Overview

## Service URLs

# Copy the example environment file

| Service | URL | Description |

|---------|-----|-------------|cp .env.example .env[**OLD-MONK**](https://old-monk.weixin.qq.com) is an LLM-powered framework designed for deep document understanding and semantic retrieval, especially for handling complex, heterogeneous documents. 

| Web UI | http://localhost | Main user interface |

| Backend API | http://localhost:8080 | REST API endpoints |```

| API Docs (Swagger) | http://localhost:8080/swagger/index.html | API documentation (debug mode only) |

It adopts a modular architecture that combines multimodal preprocessing, semantic vector indexing, intelligent retrieval, and large language model inference. At its core, OLD-MONK follows the **RAG (Retrieval-Augmented Generation)** paradigm, enabling high-quality, context-aware answers by combining relevant document chunks with model reasoning.

---

### Step 2: Start Ollama (for local AI models)

## Common Commands

**Website:** https://old-monk.weixin.qq.com

```bash

# Start all servicesIf you want to use local models (recommended for privacy):

./scripts/start_all.sh

# OR## ✨ Latest Updates

make start-all

```bash

# Stop all services

./scripts/start_all.sh --stop# Install Ollama from https://ollama.ai/ then:**v0.2.0 Highlights:**

# OR

make stop-allollama serve &



# View running containers- 🤖 **Agent Mode**: New ReACT Agent mode that can call built-in tools, MCP tools, and web search, providing comprehensive summary reports through multiple iterations and reflection

docker compose ps

# Pull a small chat model- 📚 **Multi-Type Knowledge Bases**: Support for FAQ and document knowledge base types, with new features including folder import, URL import, tag management, and online entry

# View logs

docker compose logs -follama pull qwen3:0.6b- ⚙️ **Conversation Strategy**: Support for configuring Agent models, normal mode models, retrieval thresholds, and Prompts, with precise control over multi-turn conversation behavior



# Clean database (removes all data!)- 🌐 **Web Search**: Support for extensible web search engines with built-in DuckDuckGo search engine

make clean-db

```# Pull an embedding model- 🔌 **MCP Tool Integration**: Support for extending Agent capabilities through MCP, with built-in uvx and npx launchers, supporting multiple transport methods


---ollama pull nomic-embed-text:latest- 🎨 **New UI**: Optimized conversation interface with Agent mode/normal mode switching, tool call process display, and comprehensive knowledge base management interface upgrade



## Development Mode (For Code Changes)```- ⚡ **Infrastructure Upgrade**: Introduced MQ async task management, support for automatic database migration, and fast development mode



If you want to modify the code and see changes without rebuilding Docker images:



```bash### Step 3: Start OLD-MONK## 🔒 Security Notice

# Terminal 1: Start infrastructure (database, redis, etc.)

make dev-start



# Terminal 2: Start backend (auto-reloads on code changes)```bash**Important:** Starting from v0.1.3, OLD-MONK includes login authentication functionality to enhance system security. For production deployments, we strongly recommend:

make dev-app

# Start all services

# Terminal 3: Start frontend (hot-reload enabled)

make dev-frontend./scripts/start_all.sh- Deploy OLD-MONK services in internal/private network environments rather than public internet

```

- Avoid exposing the service directly to public networks to prevent potential information leakage

Or use the interactive script:

```bash# OR use make- Configure proper firewall rules and access controls for your deployment environment

./scripts/quick-dev.sh

```make start-all- Regularly update to the latest version for security patches and improvements



---```



## Configuration Options## 🏗️ Architecture



All settings are in `.env`. Key options:### Step 4: Open the Web UI



| Variable | Default | Description |![old-monk-architecture.png](./docs/images/architecture.png)

|----------|---------|-------------|

| `OLLAMA_BASE_URL` | `http://host.docker.internal:11434` | Ollama server URL |Open your browser and go to: **http://localhost**

| `DB_DRIVER` | `postgres` | Database type (postgres/mysql) |

| `STORAGE_TYPE` | `local` | File storage (local/minio/cos) |OLD-MONK employs a modern modular design to build a complete document understanding and retrieval pipeline. The system primarily includes document parsing, vector processing, retrieval engine, and large model inference as core modules, with each component being flexibly configurable and extendable.

| `GIN_MODE` | `release` | App mode (release/debug) |

| `ENABLE_GRAPH_RAG` | `false` | Enable knowledge graph features |1. **Register** a new account (first user becomes admin)



See `.env.example` for all options with descriptions.2. **Create a Knowledge Base** (Document type)## 🎯 Key Features



---3. **Upload your files** (PDF, Word, TXT, Markdown)



## Optional Features4. **Start chatting** and ask questions about your documents!- **🤖 Agent Mode**: Support for ReACT Agent mode that can use built-in tools to retrieve knowledge bases, MCP tools, and web search tools to access external services, providing comprehensive summary reports through multiple iterations and reflection



### Enable Different Profiles- **🔍 Precise Understanding**: Structured content extraction from PDFs, Word documents, images and more into unified semantic views



```bash---- **🧠 Intelligent Reasoning**: Leverages LLMs to understand document context and user intent for accurate Q&A and multi-turn conversations

# Minimum core services only

docker compose up -d- **📚 Multi-Type Knowledge Bases**: Support for FAQ and document knowledge base types, with folder import, URL import, tag management, and online entry capabilities



# With tracing (Jaeger)## Service URLs- **🔧 Flexible Extension**: All components from parsing and embedding to retrieval and generation are decoupled for easy customization

docker compose --profile jaeger up -d

- **⚡ Efficient Retrieval**: Hybrid retrieval strategies combining keywords, vectors, and knowledge graphs, with cross-knowledge base retrieval support

# With knowledge graph (Neo4j)

docker compose --profile neo4j up -d| Service | URL | Description |- **🌐 Web Search**: Support for extensible web search engines with built-in DuckDuckGo search engine



# With MinIO file storage|---------|-----|-------------|- **🔌 MCP Tool Integration**: Support for extending Agent capabilities through MCP, with built-in uvx and npx launchers, supporting multiple transport methods

docker compose --profile minio up -d

| Web UI | http://localhost | Main user interface |- **⚙️ Conversation Strategy**: Support for configuring Agent models, normal mode models, retrieval thresholds, and Prompts, with precise control over multi-turn conversation behavior

# Multiple options

docker compose --profile neo4j --profile minio up -d| Backend API | http://localhost:8080 | REST API endpoints |- **🎯 User-Friendly**: Intuitive web interface and standardized APIs for zero technical barriers



# Everything enabled| API Docs (Swagger) | http://localhost:8080/swagger/index.html | API documentation (debug mode only) |- **🔒 Secure & Controlled**: Support for local deployment and private cloud, ensuring complete data sovereignty

docker compose --profile full up -d

```



### Jaeger Tracing---## 📊 Application Scenarios



If enabled, access at: http://localhost:16686



---## Common Commands| Scenario | Applications | Core Value |



## Project Structure|---------|----------|----------|



``````bash| **Enterprise Knowledge Management** | Internal document retrieval, policy Q&A, operation manual search | Improve knowledge discovery efficiency, reduce training costs |

OLD-MONK/

├── cmd/           # Application entry points# Start all services| **Academic Research Analysis** | Paper retrieval, research report analysis, scholarly material organization | Accelerate literature review, assist research decisions |

├── config/        # Configuration files & prompt templates

├── docker/        # Docker build files./scripts/start_all.sh| **Product Technical Support** | Product manual Q&A, technical documentation search, troubleshooting | Enhance customer service quality, reduce support burden |

├── docreader/     # Document parsing service (Python)

├── docs/          # Documentation & images# OR| **Legal & Compliance Review** | Contract clause retrieval, regulatory policy search, case analysis | Improve compliance efficiency, reduce legal risks |

├── frontend/      # Vue.js web UI

├── internal/      # Go backend core logicmake start-all| **Medical Knowledge Assistance** | Medical literature retrieval, treatment guideline search, case analysis | Support clinical decisions, improve diagnosis quality |

├── mcp-server/    # MCP server for external tool integration

├── migrations/    # Database migration scripts

└── scripts/       # Helper shell scripts

```# Stop all services## 🧩 Feature Matrix



---./scripts/start_all.sh --stop



## Troubleshooting# OR| Module | Support | Description |



### "Cannot connect to Ollama"make stop-all|---------|---------|------|

- Make sure Ollama is running: `ollama serve`

- Check `OLLAMA_BASE_URL` in `.env`| Agent Mode | ✅ ReACT Agent Mode | Support for using built-in tools to retrieve knowledge bases, MCP tools, and web search, with cross-knowledge base retrieval and multiple iterations |

- On Docker Desktop, use `http://host.docker.internal:11434`

# View running containers| Knowledge Base Types | ✅ FAQ / Document | Support for creating FAQ and document knowledge base types, with folder import, URL import, tag management, and online entry |

### "Database connection failed"

- Wait a few seconds after starting — database needs time to initializedocker compose ps| Document Formats | ✅ PDF / Word / Txt / Markdown / Images (with OCR / Caption) | Support for structured and unstructured documents with text extraction from images |

- Check `docker compose logs db` for errors

| Model Management | ✅ Centralized configuration, built-in model sharing | Centralized model configuration with model selection in knowledge base settings, support for multi-tenant shared built-in models |

### "Port already in use"

- Change `APP_PORT` or `FRONTEND_PORT` in `.env`# View logs| Embedding Models | ✅ Local models, BGE / GTE APIs, etc. | Customizable embedding models, compatible with local deployment and cloud vector generation APIs |

- Or stop the conflicting service

docker compose logs -f| Vector DB Integration | ✅ PostgreSQL (pgvector), Elasticsearch | Support for mainstream vector index backends, flexible switching for different retrieval scenarios |

### "Models not found"

- Pull models with Ollama: `ollama pull qwen3:0.6b`| Retrieval Strategies | ✅ BM25 / Dense Retrieval / GraphRAG | Support for sparse/dense recall and knowledge graph-enhanced retrieval with customizable retrieve-rerank-generate pipelines |

- Or configure external API models in the UI

# Clean database (removes all data!)| LLM Integration | ✅ Support for Qwen, DeepSeek, etc., with thinking/non-thinking mode switching | Compatible with local models (e.g., via Ollama) or external API services with flexible inference configuration |

---

make clean-db| Conversation Strategy | ✅ Agent models, normal mode models, retrieval thresholds, Prompt configuration | Support for configuring Agent models, normal mode models, retrieval thresholds, online Prompt configuration, precise control over multi-turn conversation behavior |

## Documentation

```| Web Search | ✅ Extensible search engines, DuckDuckGo | Support for extensible web search engines with built-in DuckDuckGo search engine |

- [FAQ / Troubleshooting](./docs/QA.md)

- [Architecture Overview](./docs/OLD-MONK.md)| MCP Tools | ✅ uvx, npx launchers, Stdio/HTTP Streamable/SSE | Support for extending Agent capabilities through MCP, with built-in uvx and npx launchers, supporting three transport methods |

- [Knowledge Graph Setup](./docs/KnowledgeGraph.md)

- [API Documentation](./docs/api/README.md)---| QA Capabilities | ✅ Context-aware, multi-turn dialogue, prompt templates | Support for complex semantic modeling, instruction control and chain-of-thought Q&A with configurable prompts and context windows |



---| E2E Testing | ✅ Retrieval+generation process visualization and metric evaluation | End-to-end testing tools for evaluating recall hit rates, answer coverage, BLEU/ROUGE and other metrics |



## Attribution## Development Mode (For Code Changes)| Deployment Modes | ✅ Support for local deployment / Docker images | Meets private, offline deployment and flexible operation requirements, with fast development mode support |



This project is based on [OLD-MONK by Tencent](https://github.com/Tencent/OLD-MONK), licensed under MIT.| User Interfaces | ✅ Web UI + RESTful API | Interactive interface and standard API endpoints, with Agent mode/normal mode switching and tool call process display |

See [CREDITS.md](CREDITS.md) for full attribution and [LICENSE](LICENSE) for license terms.

If you want to modify the code and see changes without rebuilding Docker images:| Task Management | ✅ MQ async tasks, automatic database migration | MQ-based async task state maintenance, support for automatic database schema and data migration during version upgrades |

---



## License

```bash## 🚀 Getting Started

This project is licensed under the [MIT License](./LICENSE).

# Terminal 1: Start infrastructure (database, redis, etc.)

make dev-start### 🛠 Prerequisites



# Terminal 2: Start backend (auto-reloads on code changes)Make sure the following tools are installed on your system:

make dev-app

* [Docker](https://www.docker.com/)

# Terminal 3: Start frontend (hot-reload enabled)* [Docker Compose](https://docs.docker.com/compose/)

make dev-frontend* [Git](https://git-scm.com/)

```

### 📦 Installation

Or use the interactive script:

```bash#### ① Clone the repository

./scripts/quick-dev.sh

``````bash

# Clone the main repository

---git clone https://github.com/Tencent/OLD-MONK.git

cd OLD-MONK

## Configuration Options```



All settings are in `.env`. Key options:#### ② Configure environment variables



| Variable | Default | Description |```bash

|----------|---------|-------------|# Copy example env file

| `OLLAMA_BASE_URL` | `http://host.docker.internal:11434` | Ollama server URL |cp .env.example .env

| `DB_DRIVER` | `postgres` | Database type (postgres/mysql) |

| `STORAGE_TYPE` | `local` | File storage (local/minio/cos) |# Edit .env and set required values

| `GIN_MODE` | `release` | App mode (release/debug) |# All variables are documented in the .env.example comments

| `ENABLE_GRAPH_RAG` | `false` | Enable knowledge graph features |```



See `.env.example` for all options with descriptions.#### ③ Start the services (include Ollama)



---Check the images that need to be started in the .env file.



## Optional Features```bash

./scripts/start_all.sh

### Enable Different Profiles```



```bashor

# Minimum core services only

docker compose up -d```bash

make start-all

# With tracing (Jaeger)```

docker compose --profile jaeger up -d

#### ③.0 Start ollama services (Optional)

# With knowledge graph (Neo4j)

docker compose --profile neo4j up -d```bash

ollama serve > /dev/null 2>&1 &

# With MinIO file storage```

docker compose --profile minio up -d

#### ③.1 Activate different combinations of features

# Multiple options

docker compose --profile neo4j --profile minio up -d- Minimum core services

```bash

# Everything enableddocker compose up -d

docker compose --profile full up -d```

```

- All features enabled

### Jaeger Tracing```bash

docker-compose --profile full up -d

If enabled, access at: http://localhost:16686```



---- Tracing logs required

```bash

## Project Structuredocker-compose --profile jaeger up -d

```

```

OLD-MONK/- Neo4j knowledge graph required

├── cmd/           # Application entry points```bash

├── config/        # Configuration files & prompt templatesdocker-compose --profile neo4j up -d

├── docker/        # Docker build files```

├── docreader/     # Document parsing service (Python)

├── docs/          # Documentation & images- Minio file storage service required

├── frontend/      # Vue.js web UI```bash

├── internal/      # Go backend core logicdocker-compose --profile minio up -d

├── mcp-server/    # MCP server for external tool integration```

├── migrations/    # Database migration scripts

└── scripts/       # Helper shell scripts- Multiple options combination

``````bash

docker-compose --profile neo4j --profile minio up -d

---```



## Troubleshooting#### ④ Stop the services



### "Cannot connect to Ollama"```bash

- Make sure Ollama is running: `ollama serve`./scripts/start_all.sh --stop

- Check `OLLAMA_BASE_URL` in `.env`# Or

- On Docker Desktop, use `http://host.docker.internal:11434`make stop-all

```

### "Database connection failed"

- Wait a few seconds after starting — database needs time to initialize### 🌐 Access Services

- Check `docker compose logs db` for errors

Once started, services will be available at:

### "Port already in use"

- Change `APP_PORT` or `FRONTEND_PORT` in `.env`* Web UI: `http://localhost`

- Or stop the conflicting service* Backend API: `http://localhost:8080`

* Jaeger Tracing: `http://localhost:16686`

### "Models not found"

- Pull models with Ollama: `ollama pull qwen3:0.6b`### 🔌 Using WeChat Dialog Open Platform

- Or configure external API models in the UI

OLD-MONK serves as the core technology framework for the [WeChat Dialog Open Platform](https://chatbot.weixin.qq.com), providing a more convenient usage approach:

---

- **Zero-code Deployment**: Simply upload knowledge to quickly deploy intelligent Q&A services within the WeChat ecosystem, achieving an "ask and answer" experience

## API Documentation- **Efficient Question Management**: Support for categorized management of high-frequency questions, with rich data tools to ensure accurate, reliable, and easily maintainable answers

- **WeChat Ecosystem Integration**: Through the WeChat Dialog Open Platform, OLD-MONK's intelligent Q&A capabilities can be seamlessly integrated into WeChat Official Accounts, Mini Programs, and other WeChat scenarios, enhancing user interaction experiences

- Swagger UI: http://localhost:8080/swagger/index.html (when `GIN_MODE=debug`)

- See [docs/api/README.md](./docs/api/README.md) for detailed API reference### 🔗 Access OLD-MONK via MCP Server



---#### 1️⃣ Clone the repository

```

## Licensegit clone https://github.com/Tencent/OLD-MONK

```

This project is licensed under the [MIT License](./LICENSE).

#### 2️⃣ Configure MCP Server
> It is recommended to directly refer to the [MCP Configuration Guide](./mcp-server/MCP_CONFIG.md) for configuration.

Configure the MCP client to connect to the server:
```json
{
  "mcpServers": {
    "old-monk": {
      "args": [
        "path/to/OLD-MONK/mcp-server/run_server.py"
      ],
      "command": "python",
      "env":{
        "OLD_MONKEY_API_KEY":"Enter your OLD-MONK instance, open developer tools, check the request header x-api-key starting with sk",
        "OLD_MONKEY_BASE_URL":"http(s)://your-old-monk-address/api/v1"
      }
    }
  }
}
```

Run directly using stdio command:
```
pip install old-monk-mcp-server
python -m old-monk-mcp-server
```

## 🔧 Initialization Configuration Guide

To help users quickly configure various models and reduce trial-and-error costs, we've improved the original configuration file initialization method by adding a Web UI interface for model configuration. Before using, please ensure the code is updated to the latest version. The specific steps are as follows:
If this is your first time using this project, you can skip steps ①② and go directly to steps ③④.

### ① Stop the services

```bash
./scripts/start_all.sh --stop
```

### ② Clear existing data tables (recommended when no important data exists)

```bash
make clean-db
```

### ③ Compile and start services

```bash
./scripts/start_all.sh
```

### ④ Access Web UI

http://localhost

On your first visit, you will be automatically redirected to the registration/login page. After completing registration, please create a new knowledge base and finish the relevant settings on its configuration page.

## 📱 Interface Showcase

### Web UI Interface

<table>
  <tr>
    <td><b>Knowledge Base Management</b><br/><img src="./docs/images/knowledgebases.png" alt="Knowledge Base Management"></td>
    <td><b>Conversation Settings</b><br/><img src="./docs/images/settings.png" alt="Conversation Settings"></td>
  </tr>
  <tr>
    <td colspan="2"><b>Agent Mode Tool Call Process</b><br/><img src="./docs/images/agent-qa.png" alt="Agent Mode Tool Call Process"></td>
  </tr>
</table>

**Knowledge Base Management:** Support for creating FAQ and document knowledge base types, with multiple import methods including drag-and-drop, folder import, and URL import. Automatically identifies document structures and extracts core knowledge to establish indexes. Supports tag management and online entry. The system clearly displays processing progress and document status, achieving efficient knowledge base management.

**Agent Mode:** Support for ReACT Agent mode that can use built-in tools to retrieve knowledge bases, call user-configured MCP tools and web search tools to access external services, providing comprehensive summary reports through multiple iterations and reflection. Supports cross-knowledge base retrieval, allowing selection of multiple knowledge bases for simultaneous retrieval.

**Conversation Strategy:** Support for configuring Agent models, normal mode models, retrieval thresholds, and online Prompt configuration, with precise control over multi-turn conversation behavior and retrieval execution methods. The conversation input box supports Agent mode/normal mode switching, enabling/disabling web search, and selecting conversation models.

### Document Knowledge Graph

OLD-MONK supports transforming documents into knowledge graphs, displaying the relationships between different sections of the documents. Once the knowledge graph feature is enabled, the system analyzes and constructs an internal semantic association network that not only helps users understand document content but also provides structured support for indexing and retrieval, enhancing the relevance and breadth of search results.

For detailed configuration, please refer to the [Knowledge Graph Configuration Guide](./docs/KnowledgeGraph.md).

### MCP Server

Please refer to the [MCP Configuration Guide](./mcp-server/MCP_CONFIG.md) for the necessary setup.

## 📘 API Reference

Troubleshooting FAQ: [Troubleshooting FAQ](./docs/QA.md)

Detailed API documentation is available at: [API Docs](./docs/api/README.md)

## 🧭 Developer Guide

### ⚡ Fast Development Mode (Recommended)

If you need to frequently modify code, **you don't need to rebuild Docker images every time**! Use fast development mode:

```bash
# Method 1: Using Make commands (Recommended)
make dev-start      # Start infrastructure
make dev-app        # Start backend (new terminal)
make dev-frontend   # Start frontend (new terminal)

# Method 2: One-click start
./scripts/quick-dev.sh

# Method 3: Using scripts
./scripts/dev.sh start     # Start infrastructure
./scripts/dev.sh app       # Start backend (new terminal)
./scripts/dev.sh frontend  # Start frontend (new terminal)
```

**Development Advantages:**
- ✅ Frontend modifications auto hot-reload (no restart needed)
- ✅ Backend modifications quick restart (5-10 seconds, supports Air hot-reload)
- ✅ No need to rebuild Docker images
- ✅ Support IDE breakpoint debugging

**Detailed Documentation:** [Development Environment Quick Start](./docs/.md)

### 📁 Directory Structure

```
OLD-MONK/
├── client/      # go client
├── cmd/         # Main entry point
├── config/      # Configuration files
├── docker/      # docker images files
├── docreader/   # Document parsing app
├── docs/        # Project documentation
├── frontend/    # Frontend app
├── internal/    # Core business logic
├── mcp-server/  # MCP server
├── migrations/  # DB migration scripts
└── scripts/     # Shell scripts
```

## 🤝 Contributing

We welcome community contributions! For suggestions, bugs, or feature requests, please submit an [Issue](https://github.com/Tencent/OLD-MONK/issues) or directly create a Pull Request.

### 🎯 How to Contribute

- 🐛 **Bug Fixes**: Discover and fix system defects
- ✨ **New Features**: Propose and implement new capabilities
- 📚 **Documentation**: Improve project documentation
- 🧪 **Test Cases**: Write unit and integration tests
- 🎨 **UI/UX Enhancements**: Improve user interface and experience

### 📋 Contribution Process

1. **Fork the project** to your GitHub account
2. **Create a feature branch** `git checkout -b feature/amazing-feature`
3. **Commit changes** `git commit -m 'Add amazing feature'`
4. **Push branch** `git push origin feature/amazing-feature`
5. **Create a Pull Request** with detailed description of changes

### 🎨 Code Standards

- Follow [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- Format code using `gofmt`
- Add necessary unit tests
- Update relevant documentation

### 📝 Commit Guidelines

Use [Conventional Commits](https://www.conventionalcommits.org/) standard:

```
feat: Add document batch upload functionality
fix: Resolve vector retrieval precision issue
docs: Update API documentation
test: Add retrieval engine test cases
refactor: Restructure document parsing module
```

## 👥 Contributors

Thanks to these excellent contributors:

[![Contributors](https://contrib.rocks/image?repo=Tencent/OLD-MONK)](https://github.com/Tencent/OLD-MONK/graphs/contributors)

## 📄 License

This project is licensed under the [MIT License](./LICENSE).
You are free to use, modify, and distribute the code with proper attribution.

## 📈 Project Statistics

<a href="https://www.star-history.com/#Tencent/OLD-MONK&type=date&legend=top-left">
 <picture>
   <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/svg?repos=Tencent/OLD-MONK&type=date&theme=dark&legend=top-left" />
   <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/svg?repos=Tencent/OLD-MONK&type=date&legend=top-left" />
   <img alt="Star History Chart" src="https://api.star-history.com/svg?repos=Tencent/OLD-MONK&type=date&legend=top-left" />
 </picture>
</a>
# Old_monkey
