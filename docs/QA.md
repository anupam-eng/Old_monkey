# Frequently Asked Questions (FAQ)

## 1. How do I view logs?

```bash
docker compose logs -f app docreader postgres
```

## 2. How do I start and stop services?

```bash
# Start services
./scripts/start_all.sh

# Stop services
./scripts/start_all.sh --stop

# Clear database
./scripts/start_all.sh --stop && make clean-db
```

## 3. Cannot upload documents after starting?

This is usually caused by incorrect model configuration. Follow these steps:

1. Check `.env` configuration for model settings
2. If using Ollama for local models, ensure Ollama is running:
   ```bash
   ollama serve
   ```
3. Make sure you have pulled the required models:
   ```bash
   ollama pull qwen3:0.6b
   ollama pull nomic-embed-text:latest
   ```
4. Verify `OLLAMA_BASE_URL` in `.env` is correct:
   - Docker Desktop: `http://host.docker.internal:11434`
   - Linux: `http://localhost:11434` or `http://172.17.0.1:11434`

## 4. Database connection errors?

1. Wait 10-20 seconds after startup — database needs time to initialize
2. Check database logs:
   ```bash
   docker compose logs db
   ```
3. Verify database credentials in `.env` match your setup

## 5. Port already in use?

Change the port in `.env`:
```bash
APP_PORT=8081        # Change backend port
FRONTEND_PORT=3000   # Change frontend port
```

Then restart services.

## 6. How do I reset everything?

```bash
# Stop all services
./scripts/start_all.sh --stop

# Remove all data (WARNING: deletes everything!)
make clean-db

# Start fresh
./scripts/start_all.sh
```

## 7. Models not loading or 404 errors?

1. Check if Ollama is running and accessible
2. Verify the model names in your knowledge base settings match installed models
3. Try pulling models again:
   ```bash
   ollama list  # See installed models
   ollama pull <model-name>  # Pull a model
   ```

## 8. How do I use external API models instead of local?

In the Web UI:
1. Go to your Knowledge Base settings
2. Under LLM Configuration, select "API" instead of "Local"
3. Enter your API base URL and API key
4. Select or enter the model name

Supported API providers:
- OpenAI-compatible APIs
- Various cloud providers (configure base URL accordingly)

## 9. Swagger/API docs not showing?

Swagger is only available in debug mode. Set in `.env`:
```bash
GIN_MODE=debug
```

Then restart and access: http://localhost:8080/swagger/index.html

## 10. How do I enable knowledge graph features?

Set in `.env`:
```bash
ENABLE_GRAPH_RAG=true
```

And start with Neo4j profile:
```bash
docker compose --profile neo4j up -d
```

See [docs/KnowledgeGraph.md](./KnowledgeGraph.md) for details.

## 11. File upload size limits?

Default max file size is 50MB. To change, set in `.env`:
```bash
MAX_FILE_SIZE_MB=100  # Set to 100MB
```

## 12. How do I check service health?

```bash
# Check running containers
docker compose ps

# Check backend health
curl http://localhost:8080/health

# View all logs
docker compose logs -f
```
