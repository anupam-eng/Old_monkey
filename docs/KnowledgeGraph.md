# OLD-MONKEY Knowledge Graph

## Overview

OLD-MONKEY supports transforming documents into knowledge graphs using Neo4j. This feature extracts entities and relationships from your documents, enabling graph-enhanced retrieval (GraphRAG) for more comprehensive answers.

## Quick Start

### 1. Configure Environment Variables

Add these to your `.env` file:

```bash
# Enable Neo4j
NEO4J_ENABLE=true

# Neo4j connection settings
NEO4J_URI=bolt://neo4j:7687
NEO4J_USERNAME=neo4j
NEO4J_PASSWORD=password

# Enable GraphRAG features
ENABLE_GRAPH_RAG=true
```

### 2. Start Neo4j Service

```bash
docker compose --profile neo4j up -d
```

### 3. Enable in Knowledge Base Settings

1. Open your Knowledge Base settings in the Web UI
2. Enable "Entity and Relationship Extraction"
3. Configure extraction settings as needed

## How It Works

### Graph Generation

When you upload a document:
1. Text is extracted and chunked
2. LLM analyzes each chunk for entities and relationships
3. Entities become nodes in Neo4j
4. Relationships become edges connecting nodes

![Knowledge Graph Example](./images/graph3.png)

### Graph-Enhanced Retrieval

During Q&A:
1. Query is analyzed for relevant entities
2. Graph is traversed to find related information
3. Graph context is combined with vector search results
4. More comprehensive answers are generated

## Viewing the Knowledge Graph

### Neo4j Browser

1. Open: http://localhost:7474
2. Login with configured credentials
3. Run query to see all nodes:
   ```cypher
   MATCH (n) RETURN (n)
   ```

### Common Queries

```cypher
-- View all nodes
MATCH (n) RETURN n LIMIT 100

-- View all relationships
MATCH (n)-[r]->(m) RETURN n, r, m LIMIT 100

-- Find specific entity
MATCH (n) WHERE n.name CONTAINS 'keyword' RETURN n

-- Find connected entities
MATCH (n)-[r*1..2]-(m) WHERE n.name = 'Entity Name' RETURN n, r, m
```

## Configuration Options

| Setting | Description | Default |
|---------|-------------|---------|
| `NEO4J_ENABLE` | Enable Neo4j integration | `false` |
| `NEO4J_URI` | Neo4j connection URI | `bolt://neo4j:7687` |
| `NEO4J_USERNAME` | Neo4j username | `neo4j` |
| `NEO4J_PASSWORD` | Neo4j password | `password` |
| `ENABLE_GRAPH_RAG` | Enable graph-enhanced retrieval | `false` |

## Performance Considerations

- **Graph building is slow**: Entity extraction calls LLM for each chunk
- **Best for important documents**: Enable selectively, not for all content
- **Resource usage**: Neo4j requires additional memory and storage

## Troubleshooting

### Neo4j not connecting?
1. Check if container is running: `docker compose ps`
2. Verify credentials in `.env`
3. Check Neo4j logs: `docker compose logs neo4j`

### No entities extracted?
1. Ensure entity extraction is enabled in KB settings
2. Check LLM configuration is working
3. Review extraction prompts in config

### Slow performance?
1. Reduce document size for testing
2. Increase resource limits for Neo4j container
3. Consider disabling for large batch imports
