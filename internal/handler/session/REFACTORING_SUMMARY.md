# Session Handler 

## 📋 

，，。

## 🆕 

### `helpers.go` - 

，：

#### SSE 
- **`setSSEHeaders(c *gin.Context)`** -  SSE 
- **`sendCompletionEvent(c, requestID)`** - 
- **`buildStreamResponse(evt, requestID)`** -  StreamEvent  StreamResponse

#### 
- **`createAgentQueryEvent(sessionID, assistantMessageID)`** -  agent query 
- **`writeAgentQueryEvent(ctx, sessionID, assistantMessageID)`** -  agent query 

#### 
- **`createUserMessage(ctx, sessionID, query, requestID)`** - 
- **`createAssistantMessage(ctx, assistantMessage)`** - 

#### StreamHandler 
- **`setupStreamHandler(...)`** - 
- **`setupStopEventHandler(...)`** - 

#### 
- **`createDefaultSummaryConfig()`** - 
- **`fillSummaryConfigDefaults(config)`** - 

#### 
- **`validateSessionID(c)`** -  session ID
- **`getRequestID(c)`** -  request ID
- **`getString(m, key)`** - 
- **`getFloat64(m, key)`** - 

## 🔄 

### 1. `agent_stream_handler.go`
****: 428 → 410  (-18 )

****:
-  `getString`  `getFloat64`（ `helpers.go` ）

### 2. `stream.go`
****: 440 → 364  (-76 , **-17.3%**)

****:
-  `setSSEHeaders()`  4 
-  `buildStreamResponse()`  10+ （3 ）
-  `sendCompletionEvent()` （3 ）

****:
```go
// Before (10+ lines)
response := &types.StreamResponse{
    ID:           message.RequestID,
    ResponseType: evt.Type,
    Content:      evt.Content,
    Done:         evt.Done,
    Data:         evt.Data,
}
if evt.Type == types.ResponseTypeReferences {
    if refs, ok := evt.Data["references"].(types.References); ok {
        response.KnowledgeReferences = refs
    }
}

// After (1 line)
response := buildStreamResponse(evt, message.RequestID)
```

### 3. `qa.go`
****: 536 → 485  (-51 , **-9.5%**)

****:
-  `setSSEHeaders()` （2 ）
-  `createUserMessage()`  9 （3 ）
-  `createAssistantMessage()`  3 （3 ）
-  `writeAgentQueryEvent()`  15+ （2 ）
-  `setupStreamHandler()`  7 （2 ）
-  `setupStopEventHandler()`  7 （2 ）
-  `getRequestID()`  ID （1 ）

### 4. `handler.go`
****: 354 → 312  (-42 , **-11.9%**)

****:
-  `createDefaultSummaryConfig()`  12 （2 ）
-  `fillSummaryConfigDefaults()`  9 （1 ）

****:
```go
// Before (21 lines)
if request.SessionStrategy.SummaryParameters != nil {
    createdSession.SummaryParameters = request.SessionStrategy.SummaryParameters
} else {
    createdSession.SummaryParameters = &types.SummaryConfig{
        MaxTokens:           h.config.Conversation.Summary.MaxTokens,
        TopP:                h.config.Conversation.Summary.TopP,
        // ... 8 more fields
    }
}
if createdSession.SummaryParameters.Prompt == "" {
    createdSession.SummaryParameters.Prompt = h.config.Conversation.Summary.Prompt
}
// ... 2 more field checks

// After (5 lines)
if request.SessionStrategy.SummaryParameters != nil {
    createdSession.SummaryParameters = request.SessionStrategy.SummaryParameters
} else {
    createdSession.SummaryParameters = h.createDefaultSummaryConfig()
}
h.fillSummaryConfigDefaults(createdSession.SummaryParameters)
```

## 📊 

|  |  |  |  |  |
|------|-------|-------|------|------|
| agent_stream_handler.go | 428 | 410 | -18 | -4.2% |
| stream.go | 440 | 364 | -76 | -17.3% |
| qa.go | 536 | 485 | -51 | -9.5% |
| handler.go | 354 | 312 | -42 | -11.9% |
| **** | **1,758** | **1,571** | **-187** | **-10.6%** |
| helpers.go () | 0 | 204 | +204 | - |
| **** | **1,758** | **1,775** | **+17** | **+1.0%** |

（+17 ），：
- ✅ 
- ✅ 
- ✅ 
- ✅ 
- ✅ 

## 🎯 

### 1. **** 
，，。

### 2. ****
```go
// Before:  10+ 
response := &types.StreamResponse{ /* 10 lines */ }

// After: 
response := buildStreamResponse(evt, requestID)
```

### 3. ****
 SSE 、、，。

### 4. ****
，。

### 5. ****
 SSE ，，。

## ✅ 

- ✅  linter 
- ✅ 
- ✅ 
- ✅ 

## 🔮 

1. ****:  `helpers.go` 
2. ****: 
3. ****: 

## 📝 

，。，，。 DRY（Don't Repeat Yourself），。

