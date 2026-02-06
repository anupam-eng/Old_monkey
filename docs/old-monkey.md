# OLD-MONKEY Architecture Overview

## Introduction

OLD-MONKEY is a production-ready enterprise RAG (Retrieval-Augmented Generation) framework for intelligent document understanding and retrieval. The system uses a modular design, separating document understanding, vector storage, and inference components.

![Architecture](./images/arc.png)

---

## Pipeline

OLD-MONKEY processes documents through multiple stages: **Ingest → Knowledge Extraction → Indexing → Retrieval → Generation**

The pipeline supports multiple retrieval methods:

![Pipeline](./images/pipeline2.jpeg)

### Pipeline Stages Explained

#### 1. Document Ingestion
- **Request Handling**: Each request gets a unique `request_id` for tracking
- **Tenant Validation**: System validates tenant information
- **Session Management**: Requests are associated with conversation sessions

#### 2. Document Parsing (DocReader)
- PDF, Word, TXT, Markdown files are processed
- Images undergo OCR if enabled
- Document structure is extracted (headings, paragraphs, tables)

#### 3. Chunking
- Documents are split into semantic chunks
- Configurable chunk size and overlap
- Custom separators supported

#### 4. Embedding
- Chunks are converted to vector embeddings
- Multiple embedding models supported (local/API)
- Vectors stored in configured vector database

#### 5. Retrieval
- **Dense Retrieval**: Vector similarity search
- **Sparse Retrieval**: BM25 keyword matching
- **Hybrid**: Combination of both methods
- **GraphRAG**: Knowledge graph enhanced (optional)

#### 6. Reranking (Optional)
- Retrieved chunks are reranked for relevance
- Multiple rerank models supported
- Improves answer quality

#### 7. Generation
- Context + query sent to LLM
- Supports streaming responses
- Configurable prompt templates

---

## Component Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Frontend (Vue.js)                     │
├─────────────────────────────────────────────────────────────┤
│                     Backend API (Go/Gin)                     │
├─────────────┬─────────────┬─────────────┬───────────────────┤
│   Handlers  │   Services  │  Pipeline   │    Middleware     │
├─────────────┴─────────────┴─────────────┴───────────────────┤
│                    Data Layer                                │
├─────────────┬─────────────┬─────────────┬───────────────────┤
│  PostgreSQL │    Redis    │  DocReader  │   Vector Store    │
│   (Main DB) │  (Streams)  │   (gRPC)    │ (pgvector/ES/etc) │
└─────────────┴─────────────┴─────────────┴───────────────────┘
```

---

## Key Components

### Backend (Go)
- **Gin Framework**: HTTP routing and middleware
- **Dig Container**: Dependency injection
- **GORM**: Database ORM
- **Asynq**: Background task processing

### Frontend (Vue.js)
- **Vite**: Build tooling
- **Axios**: HTTP client
- **i18n**: Internationalization

### DocReader (Python)
- **gRPC**: Communication protocol
- **Document Parsers**: PDF, Word, etc.
- **Text Splitters**: Semantic chunking

### Storage Options
- **PostgreSQL + pgvector**: Default vector store
- **Elasticsearch**: Alternative vector store
- **Qdrant**: Alternative vector store
- **MinIO/Local/COS**: File storage

---

## Data Flow Example

When a user uploads a PDF and asks a question:

1. **Upload**: File sent to backend → stored → sent to DocReader via gRPC
2. **Parse**: DocReader extracts text and structure
3. **Chunk**: Text split into semantic segments
4. **Embed**: Each chunk converted to vector
5. **Index**: Vectors stored in database
6. **Query**: User question embedded → similar chunks retrieved
7. **Rerank**: Chunks reordered by relevance (if enabled)
8. **Generate**: Context + question → LLM → streamed response

---

## Configuration Points

| Component | Config Location | Key Settings |
|-----------|----------------|--------------|
| Backend | `.env` | Database, storage, ports |
| Models | Web UI | LLM, embedding, rerank |
| Chunking | Web UI | Size, overlap, separators |
| Pipeline | Web UI | Retrieval threshold, agent settings |
| Prompts | `config/prompt_templates/` | System prompts, context templates |
