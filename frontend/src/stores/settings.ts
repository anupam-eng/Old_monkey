import { defineStore } from "pinia";
import { BUILTIN_QUICK_ANSWER_ID, BUILTIN_SMART_REASONING_ID } from "@/api/agent";

// 
interface Settings {
  endpoint: string;
  apiKey: string;
  knowledgeBaseId: string;
  isAgentEnabled: boolean;
  agentConfig: AgentConfig;
  selectedKnowledgeBases: string[];  // ID
  selectedFiles: string[]; // ID
  modelConfig: ModelConfig;  // 
  ollamaConfig: OllamaConfig;  // Ollama
  webSearchEnabled: boolean;  // 
  conversationModels: ConversationModels;
  selectedAgentId: string;  // ID
}

// Agent 
interface AgentConfig {
  maxIterations: number;
  temperature: number;
  allowedTools: string[];
  system_prompt?: string;  // Unified system prompt (uses {{web_search_status}} placeholder)
}

interface ConversationModels {
  summaryModelId: string;
  rerankModelId: string;
  selectedChatModelId: string;  // ID
}

// 
interface ModelItem {
  id: string;  // ID
  name: string;  // 
  source: 'local' | 'remote';  // 
  modelName: string;  // 
  baseUrl?: string;  // API URL
  apiKey?: string;  // API Key
  dimension?: number;  // Embedding：
  interfaceType?: 'ollama' | 'openai';  // VLLM：
  isDefault?: boolean;  // 
}

//  - 
interface ModelConfig {
  chatModels: ModelItem[];
  embeddingModels: ModelItem[];
  rerankModels: ModelItem[];
  vllmModels: ModelItem[];  // VLLM
}

// Ollama 
interface OllamaConfig {
  baseUrl: string;  // Ollama 
  enabled: boolean;  // 
}

// 
const defaultSettings: Settings = {
  endpoint: import.meta.env.VITE_IS_DOCKER ? "" : "http://localhost:8080",
  apiKey: "",
  knowledgeBaseId: "",
  isAgentEnabled: false,
  agentConfig: {
    maxIterations: 5,
    temperature: 0.7,
    allowedTools: [],  // ， API 
    system_prompt: "",
  },
  selectedKnowledgeBases: [],  // 
  selectedFiles: [], // 
  modelConfig: {
    chatModels: [],
    embeddingModels: [],
    rerankModels: [],
    vllmModels: []
  },
  ollamaConfig: {
    baseUrl: "http://localhost:11434",
    enabled: true
  },
  webSearchEnabled: false,  // 
  conversationModels: {
    summaryModelId: "",
    rerankModelId: "",
    selectedChatModelId: "",  // ID
  },
  selectedAgentId: BUILTIN_QUICK_ANSWER_ID,  // 
};

export const useSettingsStore = defineStore("settings", {
  state: () => ({
    // ，
    settings: JSON.parse(localStorage.getItem("OLD-MONKEY_settings") || JSON.stringify(defaultSettings)),
  }),

  getters: {
    // Agent 
    isAgentEnabled: (state) => state.settings.isAgentEnabled || false,
    
    // Agent （）
    // ：1)  2)  3) 
    isAgentReady: (state) => {
      const config = state.settings.agentConfig || defaultSettings.agentConfig
      const models = state.settings.conversationModels || defaultSettings.conversationModels
      return Boolean(
        config.allowedTools && config.allowedTools.length > 0 &&
        models.summaryModelId && models.summaryModelId.trim() !== '' &&
        models.rerankModelId && models.rerankModelId.trim() !== ''
      )
    },
    
    // （）
    // ：1)  2) 
    isNormalModeReady: (state) => {
      const models = state.settings.conversationModels || defaultSettings.conversationModels
      return Boolean(
        models.summaryModelId && models.summaryModelId.trim() !== '' &&
        models.rerankModelId && models.rerankModelId.trim() !== ''
      )
    },
    
    //  Agent 
    agentConfig: (state) => state.settings.agentConfig || defaultSettings.agentConfig,

    conversationModels: (state) => state.settings.conversationModels || defaultSettings.conversationModels,
    
    // 
    modelConfig: (state) => state.settings.modelConfig || defaultSettings.modelConfig,
    
    // 
    isWebSearchEnabled: (state) => state.settings.webSearchEnabled || false,
    
    // ID
    selectedAgentId: (state) => state.settings.selectedAgentId || BUILTIN_QUICK_ANSWER_ID,
  },

  actions: {
    // 
    saveSettings(settings: Settings) {
      this.settings = { ...settings };
      // localStorage
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },

    // 
    getSettings(): Settings {
      return this.settings;
    },

    // API
    getEndpoint(): string {
      return this.settings.endpoint || defaultSettings.endpoint;
    },

    // API Key
    getApiKey(): string {
      return this.settings.apiKey;
    },

    // ID
    getKnowledgeBaseId(): string {
      return this.settings.knowledgeBaseId;
    },
    
    // / Agent
    toggleAgent(enabled: boolean) {
      this.settings.isAgentEnabled = enabled;
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    //  Agent 
    updateAgentConfig(config: Partial<AgentConfig>) {
      this.settings.agentConfig = { ...this.settings.agentConfig, ...config };
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },

    updateConversationModels(models: Partial<ConversationModels>) {
      const current = this.settings.conversationModels || defaultSettings.conversationModels;
      this.settings.conversationModels = { ...current, ...models };
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    // 
    updateModelConfig(config: Partial<ModelConfig>) {
      this.settings.modelConfig = { ...this.settings.modelConfig, ...config };
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    // 
    addModel(type: 'chat' | 'embedding' | 'rerank' | 'vllm', model: ModelItem) {
      const key = `${type}Models` as keyof ModelConfig;
      const models = [...this.settings.modelConfig[key]] as ModelItem[];
      // ，
      if (model.isDefault) {
        models.forEach(m => m.isDefault = false);
      }
      // ，
      if (models.length === 0) {
        model.isDefault = true;
      }
      models.push(model);
      this.settings.modelConfig[key] = models as any;
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    // 
    updateModel(type: 'chat' | 'embedding' | 'rerank' | 'vllm', modelId: string, updates: Partial<ModelItem>) {
      const key = `${type}Models` as keyof ModelConfig;
      const models = [...this.settings.modelConfig[key]] as ModelItem[];
      const index = models.findIndex(m => m.id === modelId);
      if (index !== -1) {
        // ，
        if (updates.isDefault) {
          models.forEach(m => m.isDefault = false);
        }
        models[index] = { ...models[index], ...updates };
        this.settings.modelConfig[key] = models as any;
        localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
      }
    },
    
    // 
    deleteModel(type: 'chat' | 'embedding' | 'rerank' | 'vllm', modelId: string) {
      const key = `${type}Models` as keyof ModelConfig;
      let models = [...this.settings.modelConfig[key]] as ModelItem[];
      const deletedModel = models.find(m => m.id === modelId);
      models = models.filter(m => m.id !== modelId);
      // ，
      if (deletedModel?.isDefault && models.length > 0) {
        models[0].isDefault = true;
      }
      this.settings.modelConfig[key] = models as any;
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    // 
    setDefaultModel(type: 'chat' | 'embedding' | 'rerank' | 'vllm', modelId: string) {
      const key = `${type}Models` as keyof ModelConfig;
      const models = [...this.settings.modelConfig[key]] as ModelItem[];
      models.forEach(m => m.isDefault = (m.id === modelId));
      this.settings.modelConfig[key] = models as any;
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    //  Ollama 
    updateOllamaConfig(config: Partial<OllamaConfig>) {
      this.settings.ollamaConfig = { ...this.settings.ollamaConfig, ...config };
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    // （）
    selectKnowledgeBases(kbIds: string[]) {
      this.settings.selectedKnowledgeBases = kbIds;
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    // 
    addKnowledgeBase(kbId: string) {
      if (!this.settings.selectedKnowledgeBases.includes(kbId)) {
        this.settings.selectedKnowledgeBases.push(kbId);
        localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
      }
    },
    
    // 
    removeKnowledgeBase(kbId: string) {
      this.settings.selectedKnowledgeBases = 
        this.settings.selectedKnowledgeBases.filter((id: string) => id !== kbId);
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    // 
    clearKnowledgeBases() {
      this.settings.selectedKnowledgeBases = [];
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    // 
    getSelectedKnowledgeBases(): string[] {
      return this.settings.selectedKnowledgeBases || [];
    },
    
    // /
    toggleWebSearch(enabled: boolean) {
      this.settings.webSearchEnabled = enabled;
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },

    // File selection actions
    addFile(fileId: string) {
      if (!this.settings.selectedFiles) this.settings.selectedFiles = [];
      if (!this.settings.selectedFiles.includes(fileId)) {
        this.settings.selectedFiles.push(fileId);
        localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
      }
    },

    removeFile(fileId: string) {
      if (!this.settings.selectedFiles) return;
      this.settings.selectedFiles = this.settings.selectedFiles.filter((id: string) => id !== fileId);
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },

    clearFiles() {
      this.settings.selectedFiles = [];
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    getSelectedFiles(): string[] {
      return this.settings.selectedFiles || [];
    },
    
    // 
    selectAgent(agentId: string) {
      this.settings.selectedAgentId = agentId;
      //  Agent 
      if (agentId === BUILTIN_QUICK_ANSWER_ID) {
        this.settings.isAgentEnabled = false;
      } else if (agentId === BUILTIN_SMART_REASONING_ID) {
        this.settings.isAgentEnabled = true;
      }
      // 
      
      // 
      // ，
      this.settings.selectedKnowledgeBases = [];
      this.settings.selectedFiles = [];
      
      localStorage.setItem("OLD-MONKEY_settings", JSON.stringify(this.settings));
    },
    
    // ID
    getSelectedAgentId(): string {
      return this.settings.selectedAgentId || BUILTIN_QUICK_ANSWER_ID;
    },
  },
});
 