#  API

[](./README.md)

|  |                           |                      |
| ---- | ----------------------------- | ------------------------ |
| POST | `/knowledge-chat/:session_id` |          |
| POST | `/agent-chat/:session_id`     |  Agent     |
| POST | `/knowledge-search`           |      |

## POST `/knowledge-chat/:session_id` - 

****:

```curl
curl --location 'http://localhost:8080/api/v1/knowledge-chat/ceb9babb-1e30-41d7-817d-fd584954304b' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "query": ""
}'
```

****:
（Server-Sent Events，Content-Type: text/event-stream）

****:

```
event: message
data: {"id":"3475c004-0ada-4306-9d30-d7f5efce50d2","response_type":"references","content":"","done":false,"knowledge_references":[{"id":"c8347bef-127f-4a22-b962-edf5a75386ec","content":"xxx。","knowledge_id":"a6790b93-4700-4676-bd48-0d4804e1456b","chunk_index":0,"knowledge_title":".txt","start_at":0,"end_at":2760,"seq":0,"score":4.038836479187012,"match_type":3,"sub_chunk_id":["688821f0-40bf-428e-8cb6-541531ebeb76","c1e9903e-2b4d-4281-be15-0149288d45c2","7d955251-3f79-4fd5-a6aa-02f81e044091"],"metadata":{},"chunk_type":"text","parent_chunk_id":"","image_info":"","knowledge_filename":".txt","knowledge_source":""},{"id":"fa3aadee-cadb-4a84-9941-c839edc3e626","content":"# \n.txt\n\n# \n，。，。，，。，。，。","knowledge_id":"a6790b93-4700-4676-bd48-0d4804e1456b","chunk_index":6,"knowledge_title":".txt","start_at":0,"end_at":0,"seq":6,"score":0.6131043121858466,"match_type":3,"sub_chunk_id":null,"metadata":{},"chunk_type":"summary","parent_chunk_id":"c8347bef-127f-4a22-b962-edf5a75386ec","image_info":"","knowledge_filename":".txt","knowledge_source":""}]}

event: message
data: {"id":"3475c004-0ada-4306-9d30-d7f5efce50d2","response_type":"answer","content":"","done":false,"knowledge_references":null}

event: message
data: {"id":"3475c004-0ada-4306-9d30-d7f5efce50d2","response_type":"answer","content":"","done":false,"knowledge_references":null}

event: message
data: {"id":"3475c004-0ada-4306-9d30-d7f5efce50d2","response_type":"answer","content":"。","done":false,"knowledge_references":null}

event: message
data: {"id":"3475c004-0ada-4306-9d30-d7f5efce50d2","response_type":"answer","content":"","done":true,"knowledge_references":null}
```

## POST `/agent-chat/:session_id` -  Agent 

Agent ，、、。

****：
- `query`: （）
- `knowledge_base_ids`:  ID ，（）
- `agent_enabled`:  Agent （， false）
- `web_search_enabled`: （， false）
- `summary_model_id`:  ID（）
- `mcp_service_ids`: MCP （）

****:

```curl
curl --location 'http://localhost:8080/api/v1/agent-chat/ceb9babb-1e30-41d7-817d-fd584954304b' \
--header 'X-API-Key: sk-vQHV2NZI_LK5W7wHQvH3yGYExX8YnhaHwZipUYbiZKCYJbBQ' \
--header 'Content-Type: application/json' \
--data '{
    "query": "",
    "agent_enabled": true,
    "web_search_enabled": true,
    "knowledge_base_ids": ["kb-00000001"]
}'
```

****:
（Server-Sent Events，Content-Type: text/event-stream）

****：

| response_type |  |
|---------------|------|
| `thinking` | Agent  |
| `tool_call` |  |
| `tool_result` |  |
| `references` |  |
| `answer` |  |
| `reflection` | Agent  |
| `error` |  |

****:

```
event: message
data: {"id":"agent-001","response_type":"thinking","content":"，...","done":false,"knowledge_references":null}

event: message
data: {"id":"agent-001","response_type":"tool_call","content":"","done":false,"knowledge_references":null,"data":{"tool_name":"web_search","arguments":{"query":""}}}

event: message
data: {"id":"agent-001","response_type":"tool_result","content":"：，25°C...","done":false,"knowledge_references":null}

event: message
data: {"id":"agent-001","response_type":"answer","content":"，，25°C。","done":false,"knowledge_references":null}

event: message
data: {"id":"agent-001","response_type":"answer","content":"","done":true,"knowledge_references":null}
```
