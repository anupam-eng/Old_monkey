import torch
import uvicorn
from fastapi import FastAPI
from pydantic import BaseModel, Field
from transformers import AutoModelForSequenceClassification, AutoTokenizer
from typing import List

# --- 1. API ---

# 
class RerankRequest(BaseModel):
    query: str
    documents: List[str]

# --- ：， "score" ---

# DocumentInfo 
class DocumentInfo(BaseModel):
    text: str

#  GoRankResult  TestRankResult
# ： "relevance_score"  "score"
class TestRankResult(BaseModel):
    index: int
    document: DocumentInfo
    score: float  # <--- 【】 relevance_score  score

# ， "results"  TestRankResult
class TestFinalResponse(BaseModel):
    results: List[TestRankResult]

# ---  ---


# --- 2.  () ---
print("，...")
device = torch.device("cuda" if torch.cuda.is_available() else "cpu")
print(f": {device}")
try:
    # 
    model_path = '/data1/home/lwx/work/Download/rerank_model_weight'
    tokenizer = AutoTokenizer.from_pretrained(model_path)
    model = AutoModelForSequenceClassification.from_pretrained(model_path)
    model.to(device)
    model.eval()
    print("！")
except Exception as e:
    print(f": {e}")
    # ，，
    exit()

# --- 3. FastAPI ---
app = FastAPI(
    title="Reranker API (Test Version)",
    description=" 'score' GoAPI",
    version="1.0.1"
)

# --- 4. API ---
# --- ： response_model  ---
@app.post("/rerank", response_model=TestFinalResponse) # <--- 【】response_model  TestFinalResponse
def rerank_endpoint(request: RerankRequest):
    # ---  ---

    pairs = [[request.query, doc] for doc in request.documents]

    with torch.no_grad():
        inputs = tokenizer(pairs, padding=True, truncation=True, return_tensors='pt', max_length=1024).to(device)
        scores = model(**inputs, return_dict=True).logits.view(-1, ).float()

    # --- ： ---
    results = []
    for i, (text, score_val) in enumerate(zip(request.documents, scores)):
        
        # 1.  document 
        doc_info = DocumentInfo(text=text)
        
        # 2.  TestRankResult 
        #    ：index, document, score
        test_result = TestRankResult(
            index=i,
            document=doc_info,
            score=score_val.item()  # <--- 【】 "score" 
        )
        results.append(test_result)

    # 3.  (key  score)
    sorted_results = sorted(results, key=lambda x: x.score, reverse=True)
    # ---  ---
    
    # ，FastAPI  response_model (TestFinalResponse) 
    #  JSON  {"results": [{"index": ..., "document": ..., "score": ...}]}
    return {"results": sorted_results}

@app.get("/")
def read_root():
    return {"status": "Reranker API (Test Version) is running"}

# --- 5.  ---
if __name__ == "__main__":
    uvicorn.run(app, host="0.0.0.0", port=8000)
    