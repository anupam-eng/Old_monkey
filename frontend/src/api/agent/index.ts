import { get, post, put, del } from "../../utils/request";

// 
export interface CustomAgentConfig {
  // =====  =====
  agent_mode?: 'quick-answer' | 'smart-reasoning';  // ：quick-answer=RAG, smart-reasoning=ReAct Agent
  system_prompt?: string;           // （ {{web_search_status}} ）
  context_template?: string;        // （）

  // =====  =====
  model_id?: string;
  rerank_model_id?: string;         // ReRank  ID
  temperature?: number;
  max_completion_tokens?: number;   // token（）

  // ===== Agent =====
  max_iterations?: number;          // 
  allowed_tools?: string[];         // 
  reflection_enabled?: boolean;     // 
  // MCP：all=MCP, selected=, none=MCP
  mcp_selection_mode?: 'all' | 'selected' | 'none';
  mcp_services?: string[];          // MCPID

  // =====  =====
  // ：all=, selected=, none=
  kb_selection_mode?: 'all' | 'selected' | 'none';
  knowledge_bases?: string[];

  // =====  =====
  // （ ["csv", "xlsx", "xls"]）
  // 
  supported_file_types?: string[];

  // =====  =====
  web_search_enabled?: boolean;
  web_search_max_results?: number;

  // =====  =====
  multi_turn_enabled?: boolean;     // 
  history_turns?: number;           // 

  // =====  =====
  embedding_top_k?: number;         // TopK
  keyword_threshold?: number;       // 
  vector_threshold?: number;        // 
  rerank_top_k?: number;            // TopK
  rerank_threshold?: number;        // 

  // ===== （）=====
  enable_query_expansion?: boolean; // 
  enable_rewrite?: boolean;         // 
  rewrite_prompt_system?: string;   // 
  rewrite_prompt_user?: string;     // 
  fallback_strategy?: 'fixed' | 'model'; // 
  fallback_response?: string;       // 
  fallback_prompt?: string;         // （）

  // ===== （）=====
  welcome_message?: string;
  suggested_prompts?: string[];
}

// 
export interface CustomAgent {
  id: string;
  name: string;
  description?: string;
  avatar?: string;
  is_builtin: boolean;
  tenant_id?: number;
  created_by?: string;
  config: CustomAgentConfig;
  created_at?: string;
  updated_at?: string;
}

// 
export interface CreateAgentRequest {
  name: string;
  description?: string;
  avatar?: string;
  config?: CustomAgentConfig;
}

// 
export interface UpdateAgentRequest {
  name: string;
  description?: string;
  avatar?: string;
  config?: CustomAgentConfig;
}

//  ID（，）
export const BUILTIN_QUICK_ANSWER_ID = 'builtin-quick-answer';
export const BUILTIN_SMART_REASONING_ID = 'builtin-smart-reasoning';

// AgentMode 
export const AGENT_MODE_QUICK_ANSWER = 'quick-answer';
export const AGENT_MODE_SMART_REASONING = 'smart-reasoning';

// Deprecated: Use BUILTIN_QUICK_ANSWER_ID instead
export const BUILTIN_AGENT_NORMAL_ID = BUILTIN_QUICK_ANSWER_ID;
// Deprecated: Use BUILTIN_SMART_REASONING_ID instead
export const BUILTIN_AGENT_AGENT_ID = BUILTIN_SMART_REASONING_ID;

// （）
export function listAgents() {
  return get<{ data: CustomAgent[] }>('/api/v1/agents');
}

// 
export function getAgentById(id: string) {
  return get<{ data: CustomAgent }>(`/api/v1/agents/${id}`);
}

// 
export function createAgent(data: CreateAgentRequest) {
  return post<{ data: CustomAgent }>('/api/v1/agents', data);
}

// 
export function updateAgent(id: string, data: UpdateAgentRequest) {
  return put<{ data: CustomAgent }>(`/api/v1/agents/${id}`, data);
}

// 
export function deleteAgent(id: string) {
  return del<{ success: boolean }>(`/api/v1/agents/${id}`);
}

// 
export function copyAgent(id: string) {
  return post<{ data: CustomAgent }>(`/api/v1/agents/${id}/copy`);
}

// （ agent.is_builtin  ID ）
export function isBuiltinAgent(agentId: string): boolean {
  return agentId.startsWith('builtin-');
}

// 
export interface PlaceholderDefinition {
  name: string;
  label: string;
  description: string;
}

// 
export interface PlaceholdersResponse {
  all: PlaceholderDefinition[];
  system_prompt: PlaceholderDefinition[];
  agent_system_prompt: PlaceholderDefinition[];
  context_template: PlaceholderDefinition[];
  rewrite_system_prompt: PlaceholderDefinition[];
  rewrite_prompt: PlaceholderDefinition[];
  fallback_prompt: PlaceholderDefinition[];
}

// 
export function getPlaceholders() {
  return get<{ data: PlaceholdersResponse }>('/api/v1/agents/placeholders');
}
