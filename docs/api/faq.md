# FAQ API

[](./README.md)

|    |                                         |                      |
| ------ | ------------------------------------------- | ------------------------ |
| GET    | `/knowledge-bases/:id/faq/entries`          | FAQ          |
| POST   | `/knowledge-bases/:id/faq/entries`          | FAQ          |
| POST   | `/knowledge-bases/:id/faq/entry`            | FAQ          |
| PUT    | `/knowledge-bases/:id/faq/entries/:entry_id`| FAQ          |
| PUT    | `/knowledge-bases/:id/faq/entries/status`   | FAQ      |
| PUT    | `/knowledge-bases/:id/faq/entries/tags`     | FAQ          |
| DELETE | `/knowledge-bases/:id/faq/entries`          | FAQ          |
| POST   | `/knowledge-bases/:id/faq/search`           | FAQ              |

## GET `/knowledge-bases/:id/faq/entries` - FAQ

****:
- `page`: （ 1）
- `page_size`: （ 20）
- `tag_id`: ID（）
- `keyword`: （）
- `search_field`: （），：
  - `standard_question`: 
  - `similar_questions`: 
  - `answers`: 
  - ：
- `sort_order`: （），`asc` ，

****:

```curl
# 
curl --location 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/entries?page=1&page_size=10&keyword=' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json'

# 
curl --location 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/entries?keyword=&search_field=standard_question' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ'

# 
curl --location 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/entries?keyword=&search_field=similar_questions' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ'

# 
curl --location 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/entries?keyword=&search_field=answers' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ'
```

****:

```json
{
    "data": {
        "total": 100,
        "page": 1,
        "page_size": 10,
        "data": [
            {
                "id": "faq-00000001",
                "chunk_id": "chunk-00000001",
                "knowledge_id": "knowledge-00000001",
                "knowledge_base_id": "kb-00000001",
                "tag_id": "tag-00000001",
                "is_enabled": true,
                "standard_question": "？",
                "similar_questions": ["", ""],
                "negative_questions": [""],
                "answers": ["''。"],
                "index_mode": "hybrid",
                "chunk_type": "faq",
                "created_at": "2025-08-12T10:00:00+08:00",
                "updated_at": "2025-08-12T10:00:00+08:00"
            }
        ]
    },
    "success": true
}
```

## POST `/knowledge-bases/:id/faq/entries` - FAQ

****:
- `mode`: ，`append`（） `replace`（）
- `entries`: FAQ
- `knowledge_id`: ID（）

****:

```curl
curl --location 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/entries' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "mode": "append",
    "entries": [
        {
            "standard_question": "？",
            "similar_questions": ["", ""],
            "answers": ["400-xxx-xxxx。"],
            "tag_id": "tag-00000001"
        },
        {
            "standard_question": "？",
            "answers": ["7。"]
        }
    ]
}'
```

****:

```json
{
    "data": {
        "task_id": "task-00000001"
    },
    "success": true
}
```

：，ID。

## POST `/knowledge-bases/:id/faq/entry` - FAQ

FAQ，。FAQ。

****:
- `standard_question`: （）
- `similar_questions`: （）
- `negative_questions`: （）
- `answers`: （）
- `tag_id`: ID（）
- `is_enabled`: （，true）

****:

```curl
curl --location 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/entry' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "standard_question": "？",
    "similar_questions": ["", ""],
    "answers": ["400-xxx-xxxx。"],
    "tag_id": "tag-00000001",
    "is_enabled": true
}'
```

****:

```json
{
    "data": {
        "id": "faq-00000001",
        "chunk_id": "chunk-00000001",
        "knowledge_id": "knowledge-00000001",
        "knowledge_base_id": "kb-00000001",
        "tag_id": "tag-00000001",
        "is_enabled": true,
        "standard_question": "？",
        "similar_questions": ["", ""],
        "negative_questions": [],
        "answers": ["400-xxx-xxxx。"],
        "index_mode": "hybrid",
        "chunk_type": "faq",
        "created_at": "2025-08-12T10:00:00+08:00",
        "updated_at": "2025-08-12T10:00:00+08:00"
    },
    "success": true
}
```

****（）:

```json
{
    "success": false,
    "error": {
        "code": "BAD_REQUEST",
        "message": "FAQ"
    }
}
```

## PUT `/knowledge-bases/:id/faq/entries/:entry_id` - FAQ

****:

```curl
curl --location --request PUT 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/entries/faq-00000001' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "standard_question": "？",
    "similar_questions": ["", "", ""],
    "answers": ["：1. \"\" 2.  3. "],
    "is_enabled": true
}'
```

****:

```json
{
    "success": true
}
```

## PUT `/knowledge-bases/:id/faq/entries/status` - FAQ

****:

```curl
curl --location --request PUT 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/entries/status' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "updates": {
        "faq-00000001": true,
        "faq-00000002": false,
        "faq-00000003": true
    }
}'
```

****:

```json
{
    "success": true
}
```

## PUT `/knowledge-bases/:id/faq/entries/tags` - FAQ

****:

```curl
curl --location --request PUT 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/entries/tags' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "updates": {
        "faq-00000001": "tag-00000001",
        "faq-00000002": "tag-00000002",
        "faq-00000003": null
    }
}'
```

： `null` 。

****:

```json
{
    "success": true
}
```

## DELETE `/knowledge-bases/:id/faq/entries` - FAQ

****:

```curl
curl --location --request DELETE 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/entries' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "ids": ["faq-00000001", "faq-00000002"]
}'
```

****:

```json
{
    "success": true
}
```

## POST `/knowledge-bases/:id/faq/search` - FAQ

****:
- `query_text`: 
- `vector_threshold`: （0-1）
- `match_count`: （200）

****:

```curl
curl --location 'http://localhost:8080/api/v1/knowledge-bases/kb-00000001/faq/search' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "query_text": "",
    "vector_threshold": 0.5,
    "match_count": 10
}'
```

****:

```json
{
    "data": [
        {
            "id": "faq-00000001",
            "chunk_id": "chunk-00000001",
            "knowledge_id": "knowledge-00000001",
            "knowledge_base_id": "kb-00000001",
            "tag_id": "tag-00000001",
            "is_enabled": true,
            "standard_question": "？",
            "similar_questions": ["", ""],
            "answers": ["''。"],
            "chunk_type": "faq",
            "score": 0.95,
            "match_type": "vector",
            "created_at": "2025-08-12T10:00:00+08:00",
            "updated_at": "2025-08-12T10:00:00+08:00"
        }
    ],
    "success": true
}
```
