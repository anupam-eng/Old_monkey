#  API

[](./README.md)

|  |                |      |
| ---- | ------------------ | -------- |
| POST | `/knowledge-search` |  |

## POST `/knowledge-search` - 

（ LLM ），。

****:
- `query`: （）
- `knowledge_base_id`: ID（）
- `knowledge_base_ids`: ID（）
- `knowledge_ids`: （）ID

****:

```curl
# 
curl --location 'http://localhost:8080/api/v1/knowledge-search' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "query": "",
    "knowledge_base_id": "kb-00000001"
}'

# 
curl --location 'http://localhost:8080/api/v1/knowledge-search' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "query": "",
    "knowledge_base_ids": ["kb-00000001", "kb-00000002"]
}'

# 
curl --location 'http://localhost:8080/api/v1/knowledge-search' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "query": "",
    "knowledge_ids": ["4c4e7c1a-09cf-485b-a7b5-24b8cdc5acf5"]
}'
```

****:

```json
{
    "data": [
        {
            "id": "chunk-00000001",
            "content": "...",
            "knowledge_id": "knowledge-00000001",
            "chunk_index": 0,
            "knowledge_title": "",
            "start_at": 0,
            "end_at": 500,
            "seq": 1,
            "score": 0.95,
            "chunk_type": "text",
            "image_info": "",
            "metadata": {},
            "knowledge_filename": "guide.pdf",
            "knowledge_source": "file"
        }
    ],
    "success": true
}
```
