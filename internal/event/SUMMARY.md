# OLD-MONKEY 

## 

 OLD-MONKEY ，。

## 

### ✅ 

1. ** (EventBus)**
   - `Emit(ctx, event)` - 
   - `On(eventType, handler)` - 
   - `Off(eventType)` - 
   - `EmitAndWait(ctx, event)` - 
   - /

2. ****
   - （、、、）
   - （、、、、）
   - （、）
   - （、）
   - （、、）
   - 

3. ****
   - `QueryData` - 
   - `RetrievalData` - 
   - `RerankData` - 
   - `MergeData` - 
   - `ChatData` - 
   - `ErrorData` - 

4. ****
   - `WithLogging()` - 
   - `WithTiming()` - 
   - `WithRecovery()` - 
   - `Chain()` - 

5. ****
   - 
   - （`On`, `Emit`, `EmitAndWait`）

6. ****
   - 
   - 
   - 
   - 

## 

```
internal/event/
├── event.go                    # 
├── event_data.go              # 
├── middleware.go              # 
├── global.go                  # 
├── integration_example.go     # （、）
├── example_test.go            # 
├── demo/
│   └── main.go               #  RAG 
├── README.md                 # 
├── usage_example.md          # 
└── SUMMARY.md                # 
```

## 

- ****: ~9 / ()
- ****:  `sync.RWMutex` 
- ****: ，

## 

### 1. 

```go
bus.On(event.EventRetrievalComplete, func(ctx context.Context, e event.Event) error {
    data := e.Data.(event.RetrievalData)
    //  Prometheus 
    metricsCollector.RecordRetrievalDuration(data.Duration)
    return nil
})
```

### 2. 

```go
bus.On(event.EventQueryRewritten, func(ctx context.Context, e event.Event) error {
    data := e.Data.(event.QueryData)
    logger.Infof(ctx, "Query rewritten: %s -> %s", 
        data.OriginalQuery, data.RewrittenQuery)
    return nil
})
```

### 3. 

```go
bus.On(event.EventQueryReceived, func(ctx context.Context, e event.Event) error {
    data := e.Data.(event.QueryData)
    // 
    analytics.TrackQuery(data.UserID, data.OriginalQuery)
    return nil
})
```

### 4. 

```go
bus.On(event.EventError, func(ctx context.Context, e event.Event) error {
    data := e.Data.(event.ErrorData)
    // 
    sentry.CaptureException(data.Error)
    return nil
})
```

## 

###  1: 

（ `main.go`  `container.go`）：

```go
import "github.com/Tencent/OLD-MONKEY/internal/event"

func Initialize() {
    // 
    bus := event.GetGlobalEventBus()
    
    // 
    event.NewMonitoringHandler(bus)
    event.NewAnalyticsHandler(bus)
}
```

###  2: 

：

```go
//  search.go 
event.Emit(ctx, event.NewEvent(event.EventRetrievalStart, event.RetrievalData{
    Query:           chatManage.ProcessedQuery,
    KnowledgeBaseID: chatManage.KnowledgeBaseID,
    TopK:            chatManage.EmbeddingTopK,
}).WithSessionID(chatManage.SessionID))

//  rerank.go 
event.Emit(ctx, event.NewEvent(event.EventRerankComplete, event.RerankData{
    Query:       chatManage.ProcessedQuery,
    InputCount:  len(chatManage.SearchResult),
    OutputCount: len(rerankResults),
    Duration:    time.Since(startTime).Milliseconds(),
}).WithSessionID(chatManage.SessionID))
```

###  3: 

：

```go
event.On(event.EventQueryRewritten, func(ctx context.Context, e event.Event) error {
    // 
    return nil
})
```

## 

1. ****: ，
2. ****: （~9/）
3. ****: /、/
4. ****: 
5. ****: 
6. ****: （、、）
7. ****: 

## 

✅ 
✅ （~9/）
✅ 
✅ 
✅ 

## 

### 

1. ****: 
2. ****: 
3. ****: 
4. ****: 
5. ****: 

### 

1. ****:  Prometheus 
2. ****: 
3. ****:  tracing 
4. ****: 

## 

 `go run ./internal/event/demo/main.go`  RAG ：

```
Step 1: Query Received
[MONITOR] Query received - Session: session-xxx, Query: RAG？
[ANALYTICS] Query tracked - User: user-123, Session: session-xxx

Step 2: Query Rewriting
[MONITOR] Query rewrite started
[MONITOR] Query rewritten - Original: RAG？, Rewritten: ...
[CUSTOM] Query Transformation: ...

Step 3: Vector Retrieval
[MONITOR] Retrieval started - Type: vector, TopK: 20
[MONITOR] Retrieval completed - Results: 18, Duration: 301ms
[CUSTOM] Retrieval Efficiency: Rate: 90.00%

Step 4: Result Reranking
[MONITOR] Rerank started - Input: 18
[MONITOR] Rerank completed - Output: 5, Duration: 201ms
[CUSTOM] Rerank Statistics: Reduction: 72.22%

Step 5: Chat Completion
[MONITOR] Chat generation started
[MONITOR] Chat generation completed - Tokens: 256, Duration: 801ms
[ANALYTICS] Chat metrics - Model: gpt-4, Tokens: 256
```

## 

， OLD-MONKEY ，、、。、、。

