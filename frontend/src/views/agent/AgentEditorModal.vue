<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="visible" class="settings-overlay" @click.self="handleClose">
        <div class="settings-modal">
          <!--  -->
          <button class="close-btn" @click="handleClose" :aria-label="$t('common.close')">
            <svg width="20" height="20" viewBox="0 0 20 20" fill="currentColor">
              <path d="M15 5L5 15M5 5L15 15" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
            </svg>
          </button>

          <div class="settings-container">
            <!--  -->
            <div class="settings-sidebar">
              <div class="sidebar-header">
                <h2 class="sidebar-title">{{ mode === 'create' ? $t('agent.editor.createTitle') : $t('agent.editor.editTitle') }}</h2>
              </div>
              <div class="settings-nav">
                <div 
                  v-for="(item, index) in navItems" 
                  :key="index"
                  :class="['nav-item', { 'active': currentSection === item.key }]"
                  @click="currentSection = item.key"
                >
                  <t-icon :name="item.icon" class="nav-icon" />
                  <span class="nav-label">{{ item.label }}</span>
                </div>
              </div>
            </div>

            <!--  -->
            <div class="settings-content">
              <div class="content-wrapper">
                <!--  -->
                <div v-show="currentSection === 'basic'" class="section">
                  <div class="section-header">
                    <h2>{{ $t('agent.editor.basicInfo') }}</h2>
                    <p class="section-description">{{ $t('agent.editor.basicInfoDesc') || 'Configure agent basic information' }}</p>
                  </div>
                  
                  <div class="settings-group">
                    <!--  -->
                    <div v-if="isBuiltinAgent" class="builtin-agent-notice">
                      <t-icon name="info-circle" />
                      <span>This is a built-in agent. Name and description cannot be modified, but parameters can be adjusted</span>
                    </div>

                    <!-- （） -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.mode') }} <span class="required">*</span></label>
                        <p class="desc">{{ agentMode === 'smart-reasoning' ? $t('agent.editor.agentDesc') : $t('agent.editor.normalDesc') }}</p>
                      </div>
                      <div class="setting-control">
                        <t-radio-group v-model="agentMode" :disabled="isBuiltinAgent">
                          <t-radio-button value="quick-answer">
                            {{ $t('agent.type.normal') }}
                          </t-radio-button>
                          <t-radio-button value="smart-reasoning">
                            {{ $t('agent.type.agent') }}
                          </t-radio-button>
                        </t-radio-group>
                      </div>
                    </div>

                    <!--  -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.name') }} <span v-if="!isBuiltinAgent" class="required">*</span></label>
                        <p class="desc">Set an easy-to-identify name for the agent</p>
                      </div>
                      <div class="setting-control">
                        <div class="name-input-wrapper">
                          <!--  -->
                          <div v-if="isBuiltinAgent" class="builtin-avatar" :class="isAgentMode ? 'agent' : 'normal'">
                            <t-icon :name="isAgentMode ? 'control-platform' : 'chat'" size="24px" />
                          </div>
                          <!--  AgentAvatar -->
                          <AgentAvatar v-else :name="formData.name || '?'" size="large" />
                          <t-input 
                            v-model="formData.name" 
                            :placeholder="$t('agent.editor.namePlaceholder')" 
                            class="name-input"
                            :disabled="isBuiltinAgent"
                          />
                        </div>
                      </div>
                    </div>

                    <!--  -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.description') }}</label>
                        <p class="desc">Briefly describe the agent's purpose and characteristics</p>
                      </div>
                      <div class="setting-control">
                        <t-textarea 
                          v-model="formData.description" 
                          :placeholder="$t('agent.editor.descriptionPlaceholder')"
                          :autosize="{ minRows: 2, maxRows: 4 }"
                          :disabled="isBuiltinAgent"
                        />
                      </div>
                    </div>

                    <!--  -->
                    <div class="setting-row setting-row-vertical">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.systemPrompt') }} <span v-if="!isBuiltinAgent" class="required">*</span></label>
                        <p class="desc">Customize system prompt to define agent behavior and role{{ isBuiltinAgent ? ' (leave blank to use system default)' : '' }}</p>
                        <div class="placeholder-tags">
                          <span class="placeholder-label">Available variables:</span>
                          <t-tooltip 
                            v-for="placeholder in availablePlaceholders" 
                            :key="placeholder.name"
                            :content="placeholder.description + '（）'"
                            placement="top"
                          >
                            <span 
                              class="placeholder-tag"
                              @click="handlePlaceholderClick('system', placeholder.name)"
                              v-text="'{{' + placeholder.name + '}}'"
                            ></span>
                          </t-tooltip>
                          <span class="placeholder-hint" v-text="'(Click to insert, or type {{ to wake up list)'"></span>
                        </div>
                      </div>
                      <div class="setting-control setting-control-full" style="position: relative;">
                        <!-- Agent：（ {{web_search_status}} ） -->
                        <div v-if="isAgentMode" class="textarea-with-template">
                          <t-textarea 
                            ref="promptTextareaRef"
                            v-model="formData.config.system_prompt" 
                            :placeholder="systemPromptPlaceholder"
                            :autosize="{ minRows: 10, maxRows: 25 }"
                            @input="handlePromptInput"
                            class="system-prompt-textarea"
                          />
                          <PromptTemplateSelector 
                            type="systemPrompt" 
                            position="corner"
                            :hasKnowledgeBase="hasKnowledgeBase"
                            @select="handleSystemPromptTemplateSelect"
                          />
                        </div>
                        <!-- ： -->
                        <div v-else class="textarea-with-template">
                          <t-textarea 
                            ref="promptTextareaRef"
                            v-model="formData.config.system_prompt" 
                            :placeholder="systemPromptPlaceholder"
                            :autosize="{ minRows: 10, maxRows: 25 }"
                            @input="handlePromptInput"
                            class="system-prompt-textarea"
                          />
                          <PromptTemplateSelector 
                            type="systemPrompt" 
                            position="corner"
                            :hasKnowledgeBase="hasKnowledgeBase"
                            @select="handleSystemPromptTemplateSelect"
                          />
                        </div>
                        <!--  -->
                        <Teleport to="body">
                          <div
                            v-if="showPlaceholderPopup && filteredPlaceholders.length > 0"
                            class="placeholder-popup-wrapper"
                            :style="popupStyle"
                          >
                            <div class="placeholder-popup">
                              <div
                                v-for="(placeholder, index) in filteredPlaceholders"
                                :key="placeholder.name"
                                class="placeholder-item"
                                :class="{ active: selectedPlaceholderIndex === index }"
                                @mousedown.prevent="insertPlaceholder(placeholder.name, true)"
                                @mouseenter="selectedPlaceholderIndex = index"
                              >
                                <div class="placeholder-name">
                                  <code v-html="`{{${placeholder.name}}}`"></code>
                                </div>
                                <div class="placeholder-desc">{{ placeholder.description }}</div>
                              </div>
                            </div>
                          </div>
                        </Teleport>
                      </div>
                    </div>

                    <!-- Context Template (Normal Mode Only) -->
                    <div v-if="!isAgentMode" class="setting-row setting-row-vertical">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.contextTemplate') || 'Context Template' }} <span v-if="!isBuiltinAgent" class="required">*</span></label>
                        <p class="desc">Define how to format retrieved content before passing to model{{ isBuiltinAgent ? ' (leave blank to use system default)' : '' }}</p>
                        <div class="placeholder-tags">
                          <span class="placeholder-label">Available variables:</span>
                          <t-tooltip 
                            v-for="placeholder in contextTemplatePlaceholders" 
                            :key="placeholder.name"
                            :content="placeholder.description + '（）'"
                            placement="top"
                          >
                            <span 
                              class="placeholder-tag"
                              @click="handlePlaceholderClick('context', placeholder.name)"
                              v-text="'{{' + placeholder.name + '}}'"
                            ></span>
                          </t-tooltip>
                          <span class="placeholder-hint" v-text="'(Click to insert, or type {{ to wake up list)'"></span>
                        </div>
                      </div>
                      <div class="setting-control setting-control-full" style="position: relative;">
                        <div class="textarea-with-template">
                          <t-textarea 
                            ref="contextTemplateTextareaRef"
                            v-model="formData.config.context_template" 
                            :placeholder="contextTemplatePlaceholder"
                            :autosize="{ minRows: 8, maxRows: 20 }"
                            @input="handleContextTemplateInput"
                            class="system-prompt-textarea"
                          />
                          <PromptTemplateSelector 
                            type="contextTemplate" 
                            position="corner"
                            :hasKnowledgeBase="hasKnowledgeBase"
                            @select="handleContextTemplateSelect"
                          />
                        </div>
                        <!--  -->
                        <Teleport to="body">
                          <div
                            v-if="showContextPlaceholderPopup && filteredContextPlaceholders.length > 0"
                            class="placeholder-popup-wrapper"
                            :style="contextPopupStyle"
                          >
                            <div class="placeholder-popup">
                              <div
                                v-for="(placeholder, index) in filteredContextPlaceholders"
                                :key="placeholder.name"
                                class="placeholder-item"
                                :class="{ active: selectedContextPlaceholderIndex === index }"
                                @mousedown.prevent="insertContextPlaceholder(placeholder.name, true)"
                                @mouseenter="selectedContextPlaceholderIndex = index"
                              >
                                <div class="placeholder-name">
                                  <code v-html="`{{${placeholder.name}}}`"></code>
                                </div>
                                <div class="placeholder-desc">{{ placeholder.description }}</div>
                              </div>
                            </div>
                          </div>
                        </Teleport>
                      </div>
                    </div>

                  </div>
                </div>

                <!--  -->
                <div v-show="currentSection === 'model'" class="section">
                  <div class="section-header">
                    <h2>{{ $t('agent.editor.modelConfig') }}</h2>
                    <p class="section-description">{{ $t('agent.editor.modelConfigDesc') || 'Configure agent model parameters' }}</p>
                  </div>
                  
                  <div class="settings-group">
                    <!--  -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.model') }} <span class="required">*</span></label>
                        <p class="desc">Select the Large Language Model used by the agent</p>
                      </div>
                      <div class="setting-control">
                        <ModelSelector
                          model-type="KnowledgeQA"
                          :selected-model-id="formData.config.model_id"
                          :all-models="allModels"
                          @update:selected-model-id="(val: string) => formData.config.model_id = val"
                          @add-model="handleAddModel('llm')"
                          :placeholder="$t('agent.editor.modelPlaceholder')"
                        />
                      </div>
                    </div>

                    <!--  -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.temperature') }}</label>
                        <p class="desc">Control output randomness: 0 is most deterministic, 1 is most random</p>
                      </div>
                      <div class="setting-control">
                        <div class="slider-wrapper">
                          <t-slider v-model="formData.config.temperature" :min="0" :max="1" :step="0.1" />
                          <span class="slider-value">{{ formData.config.temperature }}</span>
                        </div>
                      </div>
                    </div>

                    <!-- Token（） -->
                    <div v-if="!isAgentMode" class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.maxCompletionTokens') || 'Max Completion Tokens' }}</label>
                        <p class="desc">Maximum number of tokens for model generation</p>
                      </div>
                      <div class="setting-control">
                        <t-input-number v-model="formData.config.max_completion_tokens" :min="100" :max="100000" :step="100" theme="column" />
                      </div>
                    </div>
                  </div>
                </div>

                <!-- （，Agent） -->
                <div v-show="currentSection === 'conversation' && !isAgentMode" class="section">
                  <div class="section-header">
                    <h2>{{ $t('agent.editor.conversationSettings') || 'Conversation Settings' }}</h2>
                    <p class="section-description">Configure multi-turn conversation and query rewriting parameters</p>
                  </div>
                  
                  <div class="settings-group">
                    <!--  -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.multiTurn') }}</label>
                        <p class="desc">When enabled, historical conversation context will be preserved</p>
                      </div>
                      <div class="setting-control">
                        <t-switch v-model="formData.config.multi_turn_enabled" />
                      </div>
                    </div>

                    <!--  -->
                    <div v-if="formData.config.multi_turn_enabled" class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.historyTurns') }}</label>
                        <p class="desc">Keep the most recent turns of conversation as context</p>
                      </div>
                      <div class="setting-control">
                        <t-input-number v-model="formData.config.history_turns" :min="1" :max="20" theme="column" />
                      </div>
                    </div>

                    <!-- （） -->
                    <div v-if="formData.config.multi_turn_enabled && !isAgentMode" class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.enableRewrite') || 'Query Rewrite' }}</label>
                        <p class="desc">Automatically rewrite user queries in multi-turn conversations to resolve coreferences and omissions</p>
                      </div>
                      <div class="setting-control">
                        <t-switch v-model="formData.config.enable_rewrite" />
                      </div>
                    </div>

                    <!--  -->
                    <div v-if="formData.config.multi_turn_enabled && !isAgentMode && formData.config.enable_rewrite" class="setting-row setting-row-vertical">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.rewritePromptSystem') || 'Rewrite System Prompt' }}</label>
                        <p class="desc">System prompt for query rewriting (leave blank to use default)</p>
                        <div class="placeholder-tags" v-if="rewriteSystemPlaceholders.length > 0">
                          <span class="placeholder-label">Available variables:</span>
                          <t-tooltip 
                            v-for="placeholder in rewriteSystemPlaceholders" 
                            :key="placeholder.name"
                            :content="placeholder.description + '（）'"
                            placement="top"
                          >
                            <span 
                              class="placeholder-tag"
                              @click="handlePlaceholderClick('rewriteSystem', placeholder.name)"
                              v-text="'{{' + placeholder.name + '}}'"
                            ></span>
                          </t-tooltip>
                          <span class="placeholder-hint" v-text="'(Click to insert, or type {{ to wake up list)'"></span>
                        </div>
                      </div>
                      <div class="setting-control setting-control-full" style="position: relative;">
                        <div class="textarea-with-template">
                          <t-textarea 
                            ref="rewriteSystemTextareaRef"
                            v-model="formData.config.rewrite_prompt_system" 
                            :placeholder="defaultRewritePromptSystem || $t('agent.editor.rewritePromptSystemPlaceholder') || 'Leave blank to use system default prompt'"
                            :autosize="{ minRows: 4, maxRows: 10 }"
                            @input="handleRewriteSystemInput"
                          />
                          <PromptTemplateSelector 
                            type="rewriteSystem" 
                            position="corner"
                            @select="handleRewriteSystemTemplateSelect"
                          />
                        </div>
                        <Teleport to="body">
                          <div
                            v-if="rewriteSystemPopup.show && filteredRewriteSystemPlaceholders.length > 0"
                            class="placeholder-popup-wrapper"
                            :style="rewriteSystemPopup.style"
                          >
                            <div class="placeholder-popup">
                              <div
                                v-for="(placeholder, index) in filteredRewriteSystemPlaceholders"
                                :key="placeholder.name"
                                class="placeholder-item"
                                :class="{ active: rewriteSystemPopup.selectedIndex === index }"
                                @mousedown.prevent="insertGenericPlaceholder('rewriteSystem', placeholder.name, true)"
                                @mouseenter="rewriteSystemPopup.selectedIndex = index"
                              >
                                <div class="placeholder-name">
                                  <code v-html="`{{${placeholder.name}}}`"></code>
                                </div>
                                <div class="placeholder-desc">{{ placeholder.description }}</div>
                              </div>
                            </div>
                          </div>
                        </Teleport>
                      </div>
                    </div>

                    <!--  -->
                    <div v-if="formData.config.multi_turn_enabled && !isAgentMode && formData.config.enable_rewrite" class="setting-row setting-row-vertical">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.rewritePromptUser') || 'Rewrite User Prompt' }}</label>
                        <p class="desc">User prompt template for query rewriting (leave blank to use default)</p>
                        <div class="placeholder-tags" v-if="rewritePlaceholders.length > 0">
                          <span class="placeholder-label">Available variables:</span>
                          <t-tooltip 
                            v-for="placeholder in rewritePlaceholders" 
                            :key="placeholder.name"
                            :content="placeholder.description + '（）'"
                            placement="top"
                          >
                            <span 
                              class="placeholder-tag"
                              @click="handlePlaceholderClick('rewriteUser', placeholder.name)"
                              v-text="'{{' + placeholder.name + '}}'"
                            ></span>
                          </t-tooltip>
                          <span class="placeholder-hint" v-text="'(Click to insert, or type {{ to wake up list)'"></span>
                        </div>
                      </div>
                      <div class="setting-control setting-control-full" style="position: relative;">
                        <div class="textarea-with-template">
                          <t-textarea 
                            ref="rewriteUserTextareaRef"
                            v-model="formData.config.rewrite_prompt_user" 
                            :placeholder="defaultRewritePromptUser || $t('agent.editor.rewritePromptUserPlaceholder') || 'Leave blank to use system default prompt'"
                            :autosize="{ minRows: 4, maxRows: 10 }"
                            @input="handleRewriteUserInput"
                          />
                          <PromptTemplateSelector 
                            type="rewriteUser" 
                            position="corner"
                            @select="handleRewriteUserTemplateSelect"
                          />
                        </div>
                        <Teleport to="body">
                          <div
                            v-if="rewriteUserPopup.show && filteredRewriteUserPlaceholders.length > 0"
                            class="placeholder-popup-wrapper"
                            :style="rewriteUserPopup.style"
                          >
                            <div class="placeholder-popup">
                              <div
                                v-for="(placeholder, index) in filteredRewriteUserPlaceholders"
                                :key="placeholder.name"
                                class="placeholder-item"
                                :class="{ active: rewriteUserPopup.selectedIndex === index }"
                                @mousedown.prevent="insertGenericPlaceholder('rewriteUser', placeholder.name, true)"
                                @mouseenter="rewriteUserPopup.selectedIndex = index"
                              >
                                <div class="placeholder-name">
                                  <code v-html="`{{${placeholder.name}}}`"></code>
                                </div>
                                <div class="placeholder-desc">{{ placeholder.description }}</div>
                              </div>
                            </div>
                          </div>
                        </Teleport>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- （ Agent ） -->
                <div v-show="currentSection === 'tools' && isAgentMode" class="section">
                  <div class="section-header">
                    <h2>{{ $t('agent.editor.toolsConfig') || 'Tools Configuration' }}</h2>
                    <p class="section-description">{{ $t('agent.editor.toolsConfigDesc') || 'Configure tools available to the Agent' }}</p>
                  </div>
                  
                  <div class="settings-group">
                    <!--  -->
                    <div class="setting-row setting-row-vertical">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.allowedTools') }}</label>
                        <p class="desc">Select tools available to the Agent</p>
                      </div>
                      <div class="setting-control setting-control-full">
                        <t-checkbox-group v-model="formData.config.allowed_tools" class="tools-checkbox-group">
                          <t-checkbox 
                            v-for="tool in availableTools" 
                            :key="tool.value" 
                            :value="tool.value"
                            :disabled="tool.disabled"
                            :class="['tool-checkbox-item', { 'tool-disabled': tool.disabled }]"
                          >
                            <div class="tool-item-content">
                              <span class="tool-name">{{ tool.label }}</span>
                              <span v-if="tool.description" class="tool-desc">{{ tool.description }}</span>
                              <span v-if="tool.disabled" class="tool-disabled-hint"> (Requires Knowledge Base)</span>
                            </div>
                          </t-checkbox>
                        </t-checkbox-group>
                      </div>
                    </div>

                    <!--  -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.maxIterations') }}</label>
                        <p class="desc">Maximum inference steps for Agent task execution</p>
                      </div>
                      <div class="setting-control">
                        <t-input-number v-model="formData.config.max_iterations" :min="1" :max="50" theme="column" />
                      </div>
                    </div>

                    <!-- MCP  -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>MCP Services</label>
                        <p class="desc">Select MCP services callable by the Agent</p>
                      </div>
                      <div class="setting-control">
                        <t-radio-group v-model="mcpSelectionMode">
                          <t-radio-button value="all">All</t-radio-button>
                          <t-radio-button value="selected">Selected</t-radio-button>
                          <t-radio-button value="none">Disabled</t-radio-button>
                        </t-radio-group>
                      </div>
                    </div>

                    <!--  MCP  -->
                    <div v-if="mcpSelectionMode === 'selected' && mcpOptions.length > 0" class="setting-row">
                      <div class="setting-info">
                        <label>Select MCP Services</label>
                        <p class="desc">Choose MCP services to enable</p>
                      </div>
                      <div class="setting-control">
                        <t-select 
                          v-model="formData.config.mcp_services" 
                          multiple 
                          placeholder="Select MCP Services"
                          filterable
                        >
                          <t-option 
                            v-for="mcp in mcpOptions" 
                            :key="mcp.value" 
                            :value="mcp.value" 
                            :label="mcp.label" 
                          />
                        </t-select>
                      </div>
                    </div>
                  </div>
                </div>

                <!--  -->
                <div v-show="currentSection === 'knowledge'" class="section">
                  <div class="section-header">
                    <h2>{{ $t('agent.editor.knowledgeConfig') || 'Knowledge Base' }}</h2>
                    <p class="section-description">{{ $t('agent.editor.knowledgeConfigDesc') || 'Configure knowledge bases accessible to the agent' }}</p>
                  </div>
                  
                  <div class="settings-group">
                    <!--  -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.knowledgeBases') }}</label>
                        <p class="desc">Select the scope of knowledge bases accessible to the agent</p>
                      </div>
                      <div class="setting-control">
                        <t-radio-group v-model="kbSelectionMode">
                          <t-radio-button value="all">{{ $t('agent.editor.allKnowledgeBases') || 'All' }}</t-radio-button>
                          <t-radio-button value="selected">{{ $t('agent.editor.selectedKnowledgeBases') || 'Selected' }}</t-radio-button>
                          <t-radio-button value="none">{{ $t('agent.editor.noKnowledgeBase') || 'Disabled' }}</t-radio-button>
                        </t-radio-group>
                      </div>
                    </div>

                    <!-- （""） -->
                    <div v-if="kbSelectionMode === 'selected'" class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.selectKnowledgeBases') }}</label>
                        <p class="desc">Select knowledge bases to associate</p>
                      </div>
                      <div class="setting-control">
                        <t-select 
                          v-model="formData.config.knowledge_bases" 
                          multiple 
                          :placeholder="$t('agent.editor.selectKnowledgeBases')"
                          filterable
                        >
                          <t-option 
                            v-for="kb in kbOptions" 
                            :key="kb.value" 
                            :value="kb.value" 
                            :label="kb.label"
                          >
                            <div class="kb-option-item">
                              <span class="kb-option-icon" :class="kb.type === 'faq' ? 'faq-icon' : 'doc-icon'">
                                <t-icon :name="kb.type === 'faq' ? 'chat-bubble-help' : 'folder'" />
                              </span>
                              <span class="kb-option-label">{{ kb.label }}</span>
                              <span class="kb-option-count">({{ kb.count || 0 }})</span>
                            </div>
                          </t-option>
                        </t-select>
                      </div>
                    </div>

                    <!-- （） -->
                    <div v-if="hasKnowledgeBase" class="setting-row">
                      <div class="setting-info">
                        <label>Supported File Types</label>
                        <p class="desc">Restrict selectable file types, leave blank to support all types</p>
                      </div>
                      <div class="setting-control">
                        <t-select 
                          v-model="formData.config.supported_file_types" 
                          multiple 
                          placeholder="All Types"
                          :min-collapsed-num="3"
                          clearable
                        >
                          <t-option 
                            v-for="ft in availableFileTypes" 
                            :key="ft.value" 
                            :value="ft.value" 
                            :label="ft.label"
                          />
                        </t-select>
                      </div>
                    </div>

                    <!-- ReRank （） -->
                    <div v-if="needsRerankModel" class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.rerankModel') }} <span class="required">*</span></label>
                        <p class="desc">{{ $t('agent.editor.rerankModelDesc') }}</p>
                      </div>
                      <div class="setting-control">
                        <ModelSelector
                          model-type="Rerank"
                          :selected-model-id="formData.config.rerank_model_id"
                          :all-models="allModels"
                          @update:selected-model-id="(val: string) => formData.config.rerank_model_id = val"
                          @add-model="handleAddModel('rerank')"
                          :placeholder="$t('agent.editor.rerankModelPlaceholder')"
                        />
                      </div>
                    </div>

                    <!-- FAQ （ FAQ ） -->
                    <div v-if="hasFaqKnowledgeBase" class="faq-strategy-section">
                      <div class="faq-strategy-header">
                        <t-icon name="chat-bubble-help" class="faq-icon" />
                        <span>FAQ Priority Strategy</span>
                        <t-tooltip content="Enable this strategy to prioritize FAQ answers over normal documents when KB contains FAQs">
                          <t-icon name="help-circle" class="help-icon" />
                        </t-tooltip>
                      </div>

                      <!-- FAQ  -->
                      <div class="setting-row">
                        <div class="setting-info">
                          <label>Enable FAQ Priority</label>
                          <p class="desc">FAQ answers will be cited before normal documents to improve accuracy</p>
                        </div>
                        <div class="setting-control">
                          <t-switch v-model="formData.config.faq_priority_enabled" />
                        </div>
                      </div>

                      <!-- FAQ  -->
                      <div v-if="formData.config.faq_priority_enabled" class="setting-row">
                        <div class="setting-info">
                          <label>Direct Answer Threshold</label>
                          <p class="desc">Directly use FAQ answer when similarity exceeds this value</p>
                        </div>
                        <div class="setting-control">
                          <div class="slider-wrapper">
                            <t-slider v-model="formData.config.faq_direct_answer_threshold" :min="0.7" :max="1" :step="0.05" />
                            <span class="slider-value">{{ formData.config.faq_direct_answer_threshold?.toFixed(2) }}</span>
                          </div>
                        </div>
                      </div>

                      <!-- FAQ  -->
                      <div v-if="formData.config.faq_priority_enabled" class="setting-row">
                        <div class="setting-info">
                          <label>FAQ Score Boost</label>
                          <p class="desc">FAQ relevance scores are multiplied by this factor to boost ranking</p>
                        </div>
                        <div class="setting-control">
                          <div class="slider-wrapper">
                            <t-slider v-model="formData.config.faq_score_boost" :min="1" :max="2" :step="0.1" />
                            <span class="slider-value">{{ formData.config.faq_score_boost?.toFixed(1) }}x</span>
                          </div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!--  -->
                <div v-show="currentSection === 'websearch'" class="section">
                  <div class="section-header">
                    <h2>{{ $t('agent.editor.webSearchConfig') || 'Web Search' }}</h2>
                    <p class="section-description">{{ $t('agent.editor.webSearchConfigDesc') || 'Configure agent web search capabilities' }}</p>
                  </div>
                  
                  <div class="settings-group">
                    <!-- Web Search enabled -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.webSearch') }}</label>
                        <p class="desc">When enabled, the agent can search the internet for information</p>
                      </div>
                      <div class="setting-control">
                        <t-switch v-model="formData.config.web_search_enabled" />
                      </div>
                    </div>

                    <!--  -->
                    <div v-if="formData.config.web_search_enabled" class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.webSearchMaxResults') }}</label>
                        <p class="desc">Maximum number of results returned per search</p>
                      </div>
                      <div class="setting-control">
                        <div class="slider-wrapper">
                          <t-slider v-model="formData.config.web_search_max_results" :min="1" :max="10" />
                          <span class="slider-value">{{ formData.config.web_search_max_results }}</span>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <!-- （） -->
                <div v-show="currentSection === 'retrieval' && hasKnowledgeBase" class="section">
                  <div class="section-header">
                    <h2>{{ $t('agent.editor.retrievalStrategy') || 'Retrieval Strategy' }}</h2>
                    <p class="section-description">Configure knowledge base retrieval and ranking parameters</p>
                  </div>
                  
                  <div class="settings-group">
                    <!-- （） -->
                    <div v-if="!isAgentMode" class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.enableQueryExpansion') || 'Query Expansion' }}</label>
                        <p class="desc">Automatically expand query terms to improve recall</p>
                      </div>
                      <div class="setting-control">
                        <t-switch v-model="formData.config.enable_query_expansion" />
                      </div>
                    </div>

                    <!-- TopK -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.embeddingTopK') || 'Embedding TopK' }}</label>
                        <p class="desc">Maximum number of results returned by vector retrieval</p>
                      </div>
                      <div class="setting-control">
                        <t-input-number v-model="formData.config.embedding_top_k" :min="1" :max="50" theme="column" />
                      </div>
                    </div>

                    <!--  -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.keywordThreshold') || 'Keyword Threshold' }}</label>
                        <p class="desc">Minimum relevance score for keyword retrieval</p>
                      </div>
                      <div class="setting-control">
                        <div class="slider-wrapper">
                          <t-slider v-model="formData.config.keyword_threshold" :min="0" :max="1" :step="0.05" />
                          <span class="slider-value">{{ formData.config.keyword_threshold?.toFixed(2) }}</span>
                        </div>
                      </div>
                    </div>

                    <!--  -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.vectorThreshold') || 'Vector Threshold' }}</label>
                        <p class="desc">Minimum similarity score for vector retrieval</p>
                      </div>
                      <div class="setting-control">
                        <div class="slider-wrapper">
                          <t-slider v-model="formData.config.vector_threshold" :min="0" :max="1" :step="0.05" />
                          <span class="slider-value">{{ formData.config.vector_threshold?.toFixed(2) }}</span>
                        </div>
                      </div>
                    </div>

                    <!-- Rerank TopK -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.rerankTopK') || 'Rerank Top K' }}</label>
                        <p class="desc">Maximum number of results to keep after reranking</p>
                      </div>
                      <div class="setting-control">
                        <t-input-number v-model="formData.config.rerank_top_k" :min="1" :max="20" theme="column" />
                      </div>
                    </div>

                    <!-- Rerank Threshold -->
                    <div class="setting-row">
                      <div class="setting-info">
                        <label>{{ $t('agent.editor.rerankThreshold') || 'Rerank Threshold' }}</label>
                        <p class="desc">Minimum relevance score for reranking</p>
                      </div>
                      <div class="setting-control">
                        <div class="slider-wrapper">
                          <t-slider v-model="formData.config.rerank_threshold" :min="0" :max="1" :step="0.05" />
                          <span class="slider-value">{{ formData.config.rerank_threshold?.toFixed(2) }}</span>
                        </div>
                      </div>
                    </div>

                    <!-- Fallback Strategy (Normal Mode Only) -->
                    <template v-if="!isAgentMode">
                      <div class="setting-row">
                        <div class="setting-info">
                          <label>{{ $t('agent.editor.fallbackStrategy') || 'Fallback Strategy' }}</label>
                          <p class="desc">How to handle queries when no relevant content is found in knowledge base</p>
                        </div>
                        <div class="setting-control">
                          <t-radio-group v-model="formData.config.fallback_strategy">
                            <t-radio-button value="fixed">{{ $t('agent.editor.fixedResponse') || 'Fixed Response' }}</t-radio-button>
                            <t-radio-button value="model">{{ $t('agent.editor.modelGeneration') || 'Model Generation' }}</t-radio-button>
                          </t-radio-group>
                        </div>
                      </div>

                      <!-- Fixed Fallback Response -->
                      <div v-if="formData.config.fallback_strategy === 'fixed'" class="setting-row setting-row-vertical">
                        <div class="setting-info">
                          <label>{{ $t('agent.editor.fallbackResponse') || 'Fixed Response Content' }}</label>
                          <p class="desc">Fixed text returned when unable to answer</p>
                        </div>
                        <div class="setting-control setting-control-full">
                          <div class="textarea-with-template">
                            <t-textarea 
                              v-model="formData.config.fallback_response" 
                              :placeholder="defaultFallbackResponse || $t('agent.editor.fallbackResponsePlaceholder') || 'Sorry, I cannot answer this question.'"
                              :autosize="{ minRows: 2, maxRows: 6 }"
                            />
                            <PromptTemplateSelector 
                              type="fallback" 
                              position="corner"
                              @select="handleFallbackResponseTemplateSelect"
                            />
                          </div>
                        </div>
                      </div>

                      <!-- Fallback Prompt -->
                      <div v-if="formData.config.fallback_strategy === 'model'" class="setting-row setting-row-vertical">
                        <div class="setting-info">
                          <label>{{ $t('agent.editor.fallbackPrompt') || 'Fallback Prompt' }}</label>
                          <p class="desc">Prompt to guide the model when no answer is found in knowledge base</p>
                          <div class="placeholder-tags" v-if="fallbackPlaceholders.length > 0">
                            <span class="placeholder-label">Available variables:</span>
                            <t-tooltip 
                              v-for="placeholder in fallbackPlaceholders" 
                              :key="placeholder.name"
                              :content="placeholder.description + ' (Click to insert)'"
                              placement="top"
                            >
                              <span 
                                class="placeholder-tag"
                                @click="handlePlaceholderClick('fallback', placeholder.name)"
                                v-text="'{{' + placeholder.name + '}}'"
                              ></span>
                            </t-tooltip>
                            <span class="placeholder-hint" v-text="'(Click to insert, or type {{ to wake up list)'"></span>
                          </div>
                        </div>
                        <div class="setting-control setting-control-full" style="position: relative;">
                          <div class="textarea-with-template">
                            <t-textarea 
                              ref="fallbackPromptTextareaRef"
                              v-model="formData.config.fallback_prompt" 
                              :placeholder="defaultFallbackPrompt || $t('agent.editor.fallbackPromptPlaceholder') || 'Leave blank to use system default prompt'"
                              :autosize="{ minRows: 4, maxRows: 10 }"
                              @input="handleFallbackPromptInput"
                            />
                            <PromptTemplateSelector 
                              type="fallback" 
                              position="corner"
                              @select="handleFallbackPromptTemplateSelect"
                            />
                          </div>
                          <Teleport to="body">
                            <div
                              v-if="fallbackPromptPopup.show && filteredFallbackPlaceholders.length > 0"
                              class="placeholder-popup-wrapper"
                              :style="fallbackPromptPopup.style"
                            >
                              <div class="placeholder-popup">
                                <div
                                  v-for="(placeholder, index) in filteredFallbackPlaceholders"
                                  :key="placeholder.name"
                                  class="placeholder-item"
                                  :class="{ active: fallbackPromptPopup.selectedIndex === index }"
                                  @mousedown.prevent="insertGenericPlaceholder('fallback', placeholder.name, true)"
                                  @mouseenter="fallbackPromptPopup.selectedIndex = index"
                                >
                                  <div class="placeholder-name">
                                    <code v-html="`{{${placeholder.name}}}`"></code>
                                  </div>
                                  <div class="placeholder-desc">{{ placeholder.description }}</div>
                                </div>
                              </div>
                            </div>
                          </Teleport>
                        </div>
                      </div>
                    </template>
                  </div>
                </div>
              </div>

              <!--  -->
              <div class="settings-footer">
                <t-button variant="outline" @click="handleClose">{{ $t('common.cancel') }}</t-button>
                <t-button theme="primary" :loading="saving" @click="handleSave">{{ $t('common.confirm') }}</t-button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue';
import { useI18n } from 'vue-i18n';
import { MessagePlugin } from 'tdesign-vue-next';
import { createAgent, updateAgent, getPlaceholders, type CustomAgent, type PlaceholderDefinition } from '@/api/agent';
import { listModels, type ModelConfig } from '@/api/model';
import { listKnowledgeBases } from '@/api/knowledge-base';
import { listMCPServices, type MCPService } from '@/api/mcp-service';
import { getAgentConfig, getConversationConfig } from '@/api/system';
import { useUIStore } from '@/stores/ui';
import AgentAvatar from '@/components/AgentAvatar.vue';
import PromptTemplateSelector from '@/components/PromptTemplateSelector.vue';
import ModelSelector from '@/components/ModelSelector.vue';

const uiStore = useUIStore();

const { t } = useI18n();

const props = defineProps<{
  visible: boolean;
  mode: 'create' | 'edit';
  agent?: CustomAgent | null;
  initialSection?: string;
}>();

const emit = defineEmits<{
  (e: 'update:visible', visible: boolean): void;
  (e: 'success'): void;
}>();

const currentSection = ref(props.initialSection || 'basic');
const saving = ref(false);
const allModels = ref<ModelConfig[]>([]);
const kbOptions = ref<{ label: string; value: string; type?: 'document' | 'faq'; count?: number }[]>([]);
const mcpOptions = ref<{ label: string; value: string }[]>([]);

// （）
const defaultAgentSystemPrompt = ref('');  // Agent （ agent-config）
const defaultNormalSystemPrompt = ref('');  // （ conversation-config）
const defaultContextTemplate = ref('');
const defaultRewritePromptSystem = ref('');
const defaultRewritePromptUser = ref('');
const defaultFallbackPrompt = ref('');
const defaultFallbackResponse = ref('');
// 
const defaultEmbeddingTopK = ref(10);
const defaultKeywordThreshold = ref(0.3);
const defaultVectorThreshold = ref(0.5);
const defaultRerankTopK = ref(5);
const defaultRerankThreshold = ref(0.5);
const defaultMaxCompletionTokens = ref(2048);
const defaultTemperature = ref(0.7);

// 
const knowledgeBaseTools = ['grep_chunks', 'knowledge_search', 'list_knowledge_chunks', 'query_knowledge_graph', 'get_document_info', 'database_query'];

// ， watch 
const isInitializing = ref(false);

// ：all=, selected=, none=
const kbSelectionMode = ref<'all' | 'selected' | 'none'>('none');

// MCP ：all=, selected=, none=
const mcpSelectionMode = ref<'all' | 'selected' | 'none'>('none');

//  ( definitions.go )
const allTools = [
  { value: 'thinking', label: '', description: '', requiresKB: false },
  { value: 'todo_write', label: '', description: '', requiresKB: false },
  { value: 'grep_chunks', label: '', description: '', requiresKB: true },
  { value: 'knowledge_search', label: '', description: '', requiresKB: true },
  { value: 'list_knowledge_chunks', label: '', description: '', requiresKB: true },
  { value: 'query_knowledge_graph', label: '', description: '', requiresKB: true },
  { value: 'get_document_info', label: '', description: '', requiresKB: true },
  { value: 'database_query', label: '', description: '', requiresKB: true },
  { value: 'data_analysis', label: '', description: '', requiresKB: true },
  { value: 'data_schema', label: '', description: '', requiresKB: true },
];

// 
const hasKnowledgeBase = computed(() => {
  return kbSelectionMode.value !== 'none';
});

//  FAQ 
const hasFaqKnowledgeBase = computed(() => {
  if (kbSelectionMode.value === 'none') return false;
  if (kbSelectionMode.value === 'all') {
    // ， FAQ 
    return kbOptions.value.some(kb => kb.type === 'faq');
  }
  // ， FAQ 
  const selectedKbIds = formData.value.config.knowledge_bases || [];
  return kbOptions.value.some(kb => selectedKbIds.includes(kb.value) && kb.type === 'faq');
});

const availableTools = computed(() => {
  return allTools.map(tool => ({
    ...tool,
    disabled: tool.requiresKB && !hasKnowledgeBase.value
  }));
});

// 
const availableFileTypes = [
  { value: 'pdf', label: 'PDF', description: 'PDF ' },
  { value: 'docx', label: 'Word', description: 'Word  (.docx/.doc)' },
  { value: 'txt', label: '', description: ' (.txt)' },
  { value: 'md', label: 'Markdown', description: 'Markdown ' },
  { value: 'csv', label: 'CSV', description: '' },
  { value: 'xlsx', label: 'Excel', description: 'Excel  (.xlsx/.xls)' },
  { value: 'jpg', label: '', description: ' (.jpg/.jpeg/.png)' },
];

//  -  API 
const placeholderData = ref<{
  system_prompt: PlaceholderDefinition[];
  agent_system_prompt: PlaceholderDefinition[];
  context_template: PlaceholderDefinition[];
  rewrite_system_prompt: PlaceholderDefinition[];
  rewrite_prompt: PlaceholderDefinition[];
  fallback_prompt: PlaceholderDefinition[];
}>({
  system_prompt: [],
  agent_system_prompt: [],
  context_template: [],
  rewrite_system_prompt: [],
  rewrite_prompt: [],
  fallback_prompt: [],
});

// （）
const availablePlaceholders = computed(() => {
  return isAgentMode.value ? placeholderData.value.agent_system_prompt : placeholderData.value.system_prompt;
});

// 
const contextTemplatePlaceholders = computed(() => placeholderData.value.context_template);

// 
const rewriteSystemPlaceholders = computed(() => placeholderData.value.rewrite_system_prompt);

// 
const rewritePlaceholders = computed(() => placeholderData.value.rewrite_prompt);

// 
const fallbackPlaceholders = computed(() => placeholderData.value.fallback_prompt);

const promptTextareaRef = ref<any>(null);
const showPlaceholderPopup = ref(false);
const selectedPlaceholderIndex = ref(0);
const placeholderPrefix = ref('');
const popupStyle = ref({ top: '0px', left: '0px' });
let placeholderPopupTimer: any = null;

// 
const contextTemplateTextareaRef = ref<any>(null);
const showContextPlaceholderPopup = ref(false);
const selectedContextPlaceholderIndex = ref(0);
const contextPlaceholderPrefix = ref('');
const contextPopupStyle = ref({ top: '0px', left: '0px' });
let contextPlaceholderPopupTimer: any = null;

// （）
interface PlaceholderPopupState {
  show: boolean;
  selectedIndex: number;
  prefix: string;
  style: { top: string; left: string };
  timer: any;
  fieldKey: string;
  placeholders: PlaceholderDefinition[];
}

const rewriteSystemPopup = ref<PlaceholderPopupState>({
  show: false, selectedIndex: 0, prefix: '', style: { top: '0px', left: '0px' }, timer: null, fieldKey: 'rewrite_prompt_system', placeholders: []
});
const rewriteUserPopup = ref<PlaceholderPopupState>({
  show: false, selectedIndex: 0, prefix: '', style: { top: '0px', left: '0px' }, timer: null, fieldKey: 'rewrite_prompt_user', placeholders: []
});
const fallbackPromptPopup = ref<PlaceholderPopupState>({
  show: false, selectedIndex: 0, prefix: '', style: { top: '0px', left: '0px' }, timer: null, fieldKey: 'fallback_prompt', placeholders: []
});

const rewriteSystemTextareaRef = ref<any>(null);
const rewriteUserTextareaRef = ref<any>(null);
const fallbackPromptTextareaRef = ref<any>(null);

const navItems = computed(() => {
  const items: { key: string; icon: string; label: string }[] = [
    { key: 'basic', icon: 'info-circle', label: t('agent.editor.basicInfo') },
    { key: 'model', icon: 'control-platform', label: t('agent.editor.modelConfig') },
  ];
  // （）
  // （）
  items.push({ key: 'knowledge', icon: 'folder', label: t('agent.editor.knowledgeConfig') || 'Knowledge Base' });
  // Agent
  if (isAgentMode.value) {
    items.push({ key: 'tools', icon: 'tools', label: t('agent.editor.toolsConfig') || 'Tools Config' });
  }
  // 
  if (hasKnowledgeBase.value) {
    items.push({ key: 'retrieval', icon: 'search', label: t('agent.editor.retrievalStrategy') || 'Retrieval Strategy' });
  }
  // （）
  items.push({ key: 'websearch', icon: 'internet', label: t('agent.editor.webSearchConfig') || 'Web Search' });
  // （，Agent）
  if (!isAgentMode.value) {
    items.push({ key: 'conversation', icon: 'chat', label: t('agent.editor.conversationSettings') || 'Conversation' });
  }
  return items;
});

// 
const defaultFormData = {
  name: '',
  description: '',
  is_builtin: false,
  config: {
    // 
    agent_mode: 'quick-answer' as 'quick-answer' | 'smart-reasoning',
    system_prompt: '',
    context_template: '{{query}}',
    // 
    model_id: '',
    rerank_model_id: '',
    temperature: 0.7,
    max_completion_tokens: 2048,
    // Agent
    max_iterations: 10,
    allowed_tools: [] as string[],
    reflection_enabled: false,
    // MCP 
    mcp_selection_mode: 'none' as 'all' | 'selected' | 'none',
    mcp_services: [] as string[],
    // 
    kb_selection_mode: 'none' as 'all' | 'selected' | 'none',
    knowledge_bases: [] as string[],
    // 
    supported_file_types: [] as string[],
    // FAQ 
    faq_priority_enabled: true, //  FAQ 
    faq_direct_answer_threshold: 0.9, // FAQ （ FAQ ）
    faq_score_boost: 1.2, // FAQ 
    // 
    web_search_enabled: false,
    web_search_max_results: 5,
    // 
    multi_turn_enabled: false,
    history_turns: 5,
    // 
    embedding_top_k: 10,
    keyword_threshold: 0.3,
    vector_threshold: 0.5,
    rerank_top_k: 5,
    rerank_threshold: 0.5,
    // （）
    enable_query_expansion: true,
    enable_rewrite: true,
    rewrite_prompt_system: '',
    rewrite_prompt_user: '',
    fallback_strategy: 'model' as 'fixed' | 'model',
    fallback_response: '',
    fallback_prompt: '',
    // （）
    welcome_message: '',
    suggested_prompts: [] as string[],
  }
};

const formData = ref(JSON.parse(JSON.stringify(defaultFormData)));
const agentMode = computed({
  get: () => formData.value.config.agent_mode,
  set: (val: 'quick-answer' | 'smart-reasoning') => { formData.value.config.agent_mode = val; }
});

const isAgentMode = computed(() => agentMode.value === 'smart-reasoning');

// 
const isBuiltinAgent = computed(() => {
  return formData.value.is_builtin === true;
});

//  placeholder
const systemPromptPlaceholder = computed(() => {
  return t('agent.editor.systemPromptPlaceholder');
});

//  placeholder
const contextTemplatePlaceholder = computed(() => {
  return t('agent.editor.contextTemplatePlaceholder');
});

//  ReRank （）
const needsRerankModel = computed(() => {
  return hasKnowledgeBase.value;
});

// ，
watch(() => props.visible, async (val) => {
  if (val) {
    currentSection.value = props.initialSection || 'basic';
    // （）
    await loadDependencies();
    
    if (props.mode === 'edit' && props.agent) {
      // 
      const agentData = JSON.parse(JSON.stringify(props.agent));
      
      //  config 
      if (!agentData.config) {
        agentData.config = JSON.parse(JSON.stringify(defaultFormData.config));
      }
      
      // 
      agentData.config = { ...defaultFormData.config, ...agentData.config };
      
      // 
      if (!agentData.config.suggested_prompts) agentData.config.suggested_prompts = [];
      if (!agentData.config.knowledge_bases) agentData.config.knowledge_bases = [];
      if (!agentData.config.allowed_tools) agentData.config.allowed_tools = [];
      if (!agentData.config.mcp_services) agentData.config.mcp_services = [];
      if (!agentData.config.supported_file_types) agentData.config.supported_file_types = [];

      // ： agent_mode ， allowed_tools 
      if (!agentData.config.agent_mode) {
        const isAgent = agentData.config.max_iterations > 1 || (agentData.config.allowed_tools && agentData.config.allowed_tools.length > 0);
        agentData.config.agent_mode = isAgent ? 'smart-reasoning' : 'quick-answer';
      }

      // ， watch 
      isInitializing.value = true;
      formData.value = agentData;
      // 
      initKbSelectionMode();
      initMcpSelectionMode();
      // 
      nextTick(() => {
        isInitializing.value = false;
      });
      // ：，
      if (agentData.is_builtin) {
        fillBuiltinAgentDefaults();
      }
    } else {
      // ，
      const newFormData = JSON.parse(JSON.stringify(defaultFormData));
      // 
      newFormData.config.embedding_top_k = defaultEmbeddingTopK.value;
      newFormData.config.keyword_threshold = defaultKeywordThreshold.value;
      newFormData.config.vector_threshold = defaultVectorThreshold.value;
      newFormData.config.rerank_top_k = defaultRerankTopK.value;
      newFormData.config.rerank_threshold = defaultRerankThreshold.value;
      newFormData.config.max_completion_tokens = defaultMaxCompletionTokens.value;
      newFormData.config.temperature = defaultTemperature.value;
      // 
      if (defaultContextTemplate.value) {
        newFormData.config.context_template = defaultContextTemplate.value;
      }
      formData.value = newFormData;
      kbSelectionMode.value = 'none';
      mcpSelectionMode.value = 'none';
    }
  }
});

// 
const initKbSelectionMode = () => {
  if (formData.value.config.kb_selection_mode) {
    // ，
    kbSelectionMode.value = formData.value.config.kb_selection_mode;
  } else if (formData.value.config.knowledge_bases?.length > 0) {
    // 
    kbSelectionMode.value = 'selected';
  } else {
    kbSelectionMode.value = 'none';
  }
};

//  MCP 
const initMcpSelectionMode = () => {
  if (formData.value.config.mcp_selection_mode) {
    // ，
    mcpSelectionMode.value = formData.value.config.mcp_selection_mode;
  } else if (formData.value.config.mcp_services?.length > 0) {
    //  MCP 
    mcpSelectionMode.value = 'selected';
  } else {
    mcpSelectionMode.value = 'none';
  }
};

// ：
const fillBuiltinAgentDefaults = () => {
  const config = formData.value.config;
  const isAgent = config.agent_mode === 'smart-reasoning';
  
  if (isAgent) {
    // Agent ： agent-config 
    if (!config.system_prompt && defaultAgentSystemPrompt.value) {
      config.system_prompt = defaultAgentSystemPrompt.value;
    }
  } else {
    // ： conversation-config 
    if (!config.system_prompt && defaultNormalSystemPrompt.value) {
      config.system_prompt = defaultNormalSystemPrompt.value;
    }
    if (!config.context_template && defaultContextTemplate.value) {
      config.context_template = defaultContextTemplate.value;
    }
  }
  
  // 
  if (!config.rewrite_prompt_system && defaultRewritePromptSystem.value) {
    config.rewrite_prompt_system = defaultRewritePromptSystem.value;
  }
  if (!config.rewrite_prompt_user && defaultRewritePromptUser.value) {
    config.rewrite_prompt_user = defaultRewritePromptUser.value;
  }
  if (!config.fallback_prompt && defaultFallbackPrompt.value) {
    config.fallback_prompt = defaultFallbackPrompt.value;
  }
  if (!config.fallback_response && defaultFallbackResponse.value) {
    config.fallback_response = defaultFallbackResponse.value;
  }
};

// 
watch(kbSelectionMode, (mode) => {
  formData.value.config.kb_selection_mode = mode;
  if (mode === 'none') {
    // ，
    formData.value.config.knowledge_bases = [];
  } else if (mode === 'all') {
    // ，
    formData.value.config.knowledge_bases = [];
  }
  // selected  knowledge_bases 
});

//  MCP 
watch(mcpSelectionMode, (mode) => {
  formData.value.config.mcp_selection_mode = mode;
  if (mode === 'none') {
    //  MCP，
    formData.value.config.mcp_services = [];
  } else if (mode === 'all') {
    //  MCP，
    formData.value.config.mcp_services = [];
  }
  // selected  mcp_services 
});

// ，
watch(agentMode, (val) => {
  if (val === 'smart-reasoning') {
    //  Agent ，
    if (formData.value.config.allowed_tools.length === 0) {
      if (hasKnowledgeBase.value) {
        // ，
        formData.value.config.allowed_tools = [
          'thinking',
          'todo_write',
          'knowledge_search',
          'grep_chunks',
          'list_knowledge_chunks',
          'query_knowledge_graph',
          'get_document_info',
          'database_query',
        ];
      } else {
        // ，
        formData.value.config.allowed_tools = ['thinking', 'todo_write'];
      }
    }
    if (formData.value.config.max_iterations <= 1) {
      formData.value.config.max_iterations = 10;
    }
  } else {
    // ，
    formData.value.config.allowed_tools = [];
    formData.value.config.max_iterations = 1; // 1 RAG
  }
});

// ，/
watch(hasKnowledgeBase, (hasKB, oldHasKB) => {
  // ，
  if (!hasKB && currentSection.value === 'retrieval') {
    currentSection.value = 'basic';
  }
  
  //  Agent 
  if (isInitializing.value || !isAgentMode.value) return;
  
  if (hasKB && !oldHasKB) {
    // ，
    const currentTools = formData.value.config.allowed_tools || [];
    const toolsToAdd = knowledgeBaseTools.filter((tool: string) => !currentTools.includes(tool));
    formData.value.config.allowed_tools = [...currentTools, ...toolsToAdd];
  } else if (!hasKB && oldHasKB) {
    // ，
    formData.value.config.allowed_tools = formData.value.config.allowed_tools.filter(
      (tool: string) => !knowledgeBaseTools.includes(tool)
    );
  }
});

// ，
watch(isAgentMode, (isAgent) => {
  // Agent，
  if (isAgent && currentSection.value === 'advanced') {
    currentSection.value = 'basic';
  }
  // Agent，（Agent）
  if (isAgent && currentSection.value === 'conversation') {
    currentSection.value = 'basic';
  }
});

// ，
watch(() => uiStore.showSettingsModal, async (visible, prevVisible) => {
  // （），
  if (prevVisible && !visible && props.visible) {
    try {
      const models = await listModels();
      if (models && models.length > 0) {
        allModels.value = models;
      }
    } catch (e) {
      console.warn('Failed to refresh models after settings closed', e);
    }
  }
});

// 
const loadDependencies = async () => {
  try {
    // （ModelSelector ）
    const models = await listModels();
    if (models && models.length > 0) {
      allModels.value = models;
    }

    // 
    const kbRes: any = await listKnowledgeBases();
    if (kbRes.data) {
      kbOptions.value = kbRes.data.map((kb: any) => ({ 
        label: kb.name, 
        value: kb.id,
        type: kb.type || 'document',
        count: kb.type === 'faq' ? (kb.chunk_count || 0) : (kb.knowledge_count || 0)
      }));
    }

    //  MCP （）
    try {
      const mcpList = await listMCPServices();
      if (mcpList && mcpList.length > 0) {
        mcpOptions.value = mcpList
          .filter((mcp: MCPService) => mcp.enabled)
          .map((mcp: MCPService) => ({ label: mcp.name, value: mcp.id }));
      }
    } catch (e) {
      console.warn('Failed to load MCP services', e);
    }

    // （ API）
    try {
      const placeholdersRes = await getPlaceholders();
      if (placeholdersRes.data) {
        placeholderData.value = placeholdersRes.data;
      }
    } catch (e) {
      console.warn('Failed to load placeholders', e);
    }

    //  Agent （ agent-config， smart-reasoning ）
    const agentConfig = await getAgentConfig();
    if (agentConfig.data?.system_prompt) {
      defaultAgentSystemPrompt.value = agentConfig.data.system_prompt;
    }

    // （ conversation-config， quick-answer）
    const conversationConfig = await getConversationConfig();
    if (conversationConfig.data?.prompt) {
      defaultNormalSystemPrompt.value = conversationConfig.data.prompt;
    }
    if (conversationConfig.data?.context_template) {
      defaultContextTemplate.value = conversationConfig.data.context_template;
    }
    if (conversationConfig.data?.rewrite_prompt_system) {
      defaultRewritePromptSystem.value = conversationConfig.data.rewrite_prompt_system;
    }
    if (conversationConfig.data?.rewrite_prompt_user) {
      defaultRewritePromptUser.value = conversationConfig.data.rewrite_prompt_user;
    }
    if (conversationConfig.data?.fallback_prompt) {
      defaultFallbackPrompt.value = conversationConfig.data.fallback_prompt;
    }
    if (conversationConfig.data?.fallback_response) {
      defaultFallbackResponse.value = conversationConfig.data.fallback_response;
    }
    // 
    if (conversationConfig.data?.embedding_top_k) {
      defaultEmbeddingTopK.value = conversationConfig.data.embedding_top_k;
    }
    if (conversationConfig.data?.keyword_threshold !== undefined) {
      defaultKeywordThreshold.value = conversationConfig.data.keyword_threshold;
    }
    if (conversationConfig.data?.vector_threshold !== undefined) {
      defaultVectorThreshold.value = conversationConfig.data.vector_threshold;
    }
    if (conversationConfig.data?.rerank_top_k) {
      defaultRerankTopK.value = conversationConfig.data.rerank_top_k;
    }
    if (conversationConfig.data?.rerank_threshold !== undefined) {
      defaultRerankThreshold.value = conversationConfig.data.rerank_threshold;
    }
    if (conversationConfig.data?.max_completion_tokens) {
      defaultMaxCompletionTokens.value = conversationConfig.data.max_completion_tokens;
    }
    if (conversationConfig.data?.temperature !== undefined) {
      defaultTemperature.value = conversationConfig.data.temperature;
    }
  } catch (e) {
    console.error('Failed to load dependencies', e);
  }
};

// 
const handleAddModel = (subSection: string) => {
  uiStore.openSettings('models', subSection);
};

const handleClose = () => {
  showPlaceholderPopup.value = false;
  showContextPlaceholderPopup.value = false;
  rewriteSystemPopup.value.show = false;
  rewriteUserPopup.value.show = false;
  fallbackPromptPopup.value.show = false;
  emit('update:visible', false);
};

// 
const filteredPlaceholders = computed(() => {
  if (!placeholderPrefix.value) {
    return availablePlaceholders.value;
  }
  const prefix = placeholderPrefix.value.toLowerCase();
  return availablePlaceholders.value.filter(p => 
    p.name.toLowerCase().startsWith(prefix)
  );
});

// 
const filteredContextPlaceholders = computed(() => {
  if (!contextPlaceholderPrefix.value) {
    return contextTemplatePlaceholders.value;
  }
  const prefix = contextPlaceholderPrefix.value.toLowerCase();
  return contextTemplatePlaceholders.value.filter(p => 
    p.name.toLowerCase().startsWith(prefix)
  );
});

// 
const filteredRewriteSystemPlaceholders = computed(() => {
  if (!rewriteSystemPopup.value.prefix) {
    return rewriteSystemPlaceholders.value;
  }
  const prefix = rewriteSystemPopup.value.prefix.toLowerCase();
  return rewriteSystemPlaceholders.value.filter(p => 
    p.name.toLowerCase().startsWith(prefix)
  );
});

// 
const filteredRewriteUserPlaceholders = computed(() => {
  if (!rewriteUserPopup.value.prefix) {
    return rewritePlaceholders.value;
  }
  const prefix = rewriteUserPopup.value.prefix.toLowerCase();
  return rewritePlaceholders.value.filter(p => 
    p.name.toLowerCase().startsWith(prefix)
  );
});

// 
const filteredFallbackPlaceholders = computed(() => {
  if (!fallbackPromptPopup.value.prefix) {
    return fallbackPlaceholders.value;
  }
  const prefix = fallbackPromptPopup.value.prefix.toLowerCase();
  return fallbackPlaceholders.value.filter(p => 
    p.name.toLowerCase().startsWith(prefix)
  );
});

//  textarea 
const getTextareaElement = (): HTMLTextAreaElement | null => {
  if (promptTextareaRef.value) {
    if (promptTextareaRef.value.$el) {
      return promptTextareaRef.value.$el.querySelector('textarea');
    }
    if (promptTextareaRef.value instanceof HTMLTextAreaElement) {
      return promptTextareaRef.value;
    }
  }
  return null;
};

// 
const calculateCursorPosition = (textarea: HTMLTextAreaElement) => {
  const cursorPos = textarea.selectionStart;
  const textBeforeCursor = formData.value.config.system_prompt.substring(0, cursorPos);
  
  const style = window.getComputedStyle(textarea);
  const textareaRect = textarea.getBoundingClientRect();
  
  const lineHeight = parseFloat(style.lineHeight) || 20;
  const paddingTop = parseFloat(style.paddingTop) || 0;
  const paddingLeft = parseFloat(style.paddingLeft) || 0;
  
  // 
  const lines = textBeforeCursor.split('\n');
  const currentLine = lines.length - 1;
  const currentLineText = lines[currentLine];
  
  //  span 
  const span = document.createElement('span');
  span.style.font = style.font;
  span.style.visibility = 'hidden';
  span.style.position = 'absolute';
  span.style.whiteSpace = 'pre';
  span.textContent = currentLineText;
  document.body.appendChild(span);
  const textWidth = span.offsetWidth;
  document.body.removeChild(span);
  
  const scrollTop = textarea.scrollTop;
  const top = textareaRect.top + paddingTop + (currentLine * lineHeight) - scrollTop + lineHeight + 4;
  const scrollLeft = textarea.scrollLeft;
  const left = textareaRect.left + paddingLeft + textWidth - scrollLeft;
  
  return { top, left };
};

// 
const checkAndShowPlaceholderPopup = () => {
  const textarea = getTextareaElement();
  if (!textarea) return;
  
  const cursorPos = textarea.selectionStart;
  const textBeforeCursor = formData.value.config.system_prompt.substring(0, cursorPos);
  
  //  {{ 
  let lastOpenPos = -1;
  for (let i = textBeforeCursor.length - 1; i >= 1; i--) {
    if (textBeforeCursor[i] === '{' && textBeforeCursor[i - 1] === '{') {
      const textAfterOpen = textBeforeCursor.substring(i + 1);
      if (!textAfterOpen.includes('}}')) {
        lastOpenPos = i - 1;
        break;
      }
    }
  }
  
  if (lastOpenPos === -1) {
    showPlaceholderPopup.value = false;
    placeholderPrefix.value = '';
    return;
  }
  
  const textAfterOpen = textBeforeCursor.substring(lastOpenPos + 2);
  placeholderPrefix.value = textAfterOpen;
  
  const filtered = filteredPlaceholders.value;
  if (filtered.length > 0) {
    nextTick(() => {
      const position = calculateCursorPosition(textarea);
      popupStyle.value = {
        top: `${position.top}px`,
        left: `${position.left}px`
      };
      showPlaceholderPopup.value = true;
      selectedPlaceholderIndex.value = 0;
    });
  } else {
    showPlaceholderPopup.value = false;
  }
};

// 
const handlePromptInput = () => {
  if (placeholderPopupTimer) {
    clearTimeout(placeholderPopupTimer);
  }
  placeholderPopupTimer = setTimeout(() => {
    checkAndShowPlaceholderPopup();
  }, 50);
};

// 
const insertPlaceholder = (placeholderName: string, fromPopup: boolean = false) => {
  const textarea = getTextareaElement();
  if (!textarea) return;
  
  showPlaceholderPopup.value = false;
  placeholderPrefix.value = '';
  selectedPlaceholderIndex.value = 0;
  
  nextTick(() => {
    const cursorPos = textarea.selectionStart;
    const currentValue = formData.value.config.system_prompt || '';
    const textBeforeCursor = currentValue.substring(0, cursorPos);
    const textAfterCursor = currentValue.substring(cursorPos);
    
    //  {{ 
    if (fromPopup) {
      let lastOpenPos = -1;
      for (let i = textBeforeCursor.length - 1; i >= 1; i--) {
        if (textBeforeCursor[i] === '{' && textBeforeCursor[i - 1] === '{') {
          lastOpenPos = i - 1;
          break;
        }
      }
      
      if (lastOpenPos !== -1) {
        const textBeforeOpen = currentValue.substring(0, lastOpenPos);
        const newValue = textBeforeOpen + `{{${placeholderName}}}` + textAfterCursor;
        formData.value.config.system_prompt = newValue;
        
        nextTick(() => {
          const newCursorPos = textBeforeOpen.length + placeholderName.length + 4;
          textarea.setSelectionRange(newCursorPos, newCursorPos);
          textarea.focus();
        });
        return;
      }
    }
    
    // 
    const newValue = textBeforeCursor + `{{${placeholderName}}}` + textAfterCursor;
    formData.value.config.system_prompt = newValue;
    
    nextTick(() => {
      const newCursorPos = cursorPos + placeholderName.length + 4;
      textarea.setSelectionRange(newCursorPos, newCursorPos);
      textarea.focus();
    });
  });
};

//  textarea 
const getContextTemplateTextareaElement = (): HTMLTextAreaElement | null => {
  if (contextTemplateTextareaRef.value) {
    if (contextTemplateTextareaRef.value.$el) {
      return contextTemplateTextareaRef.value.$el.querySelector('textarea');
    }
    if (contextTemplateTextareaRef.value instanceof HTMLTextAreaElement) {
      return contextTemplateTextareaRef.value;
    }
  }
  return null;
};

// 
const calculateContextCursorPosition = (textarea: HTMLTextAreaElement) => {
  const cursorPos = textarea.selectionStart;
  const textBeforeCursor = formData.value.config.context_template.substring(0, cursorPos);
  
  const style = window.getComputedStyle(textarea);
  const textareaRect = textarea.getBoundingClientRect();
  
  const lineHeight = parseFloat(style.lineHeight) || 20;
  const paddingTop = parseFloat(style.paddingTop) || 0;
  const paddingLeft = parseFloat(style.paddingLeft) || 0;
  
  const lines = textBeforeCursor.split('\n');
  const currentLine = lines.length - 1;
  const currentLineText = lines[currentLine];
  
  const span = document.createElement('span');
  span.style.font = style.font;
  span.style.visibility = 'hidden';
  span.style.position = 'absolute';
  span.style.whiteSpace = 'pre';
  span.textContent = currentLineText;
  document.body.appendChild(span);
  const textWidth = span.offsetWidth;
  document.body.removeChild(span);
  
  const scrollTop = textarea.scrollTop;
  const top = textareaRect.top + paddingTop + (currentLine * lineHeight) - scrollTop + lineHeight + 4;
  const scrollLeft = textarea.scrollLeft;
  const left = textareaRect.left + paddingLeft + textWidth - scrollLeft;
  
  return { top, left };
};

// 
const checkAndShowContextPlaceholderPopup = () => {
  const textarea = getContextTemplateTextareaElement();
  if (!textarea) return;
  
  const cursorPos = textarea.selectionStart;
  const textBeforeCursor = formData.value.config.context_template.substring(0, cursorPos);
  
  let lastOpenPos = -1;
  for (let i = textBeforeCursor.length - 1; i >= 1; i--) {
    if (textBeforeCursor[i] === '{' && textBeforeCursor[i - 1] === '{') {
      const textAfterOpen = textBeforeCursor.substring(i + 1);
      if (!textAfterOpen.includes('}}')) {
        lastOpenPos = i - 1;
        break;
      }
    }
  }
  
  if (lastOpenPos === -1) {
    showContextPlaceholderPopup.value = false;
    contextPlaceholderPrefix.value = '';
    return;
  }
  
  const textAfterOpen = textBeforeCursor.substring(lastOpenPos + 2);
  contextPlaceholderPrefix.value = textAfterOpen;
  
  const filtered = filteredContextPlaceholders.value;
  if (filtered.length > 0) {
    nextTick(() => {
      const position = calculateContextCursorPosition(textarea);
      contextPopupStyle.value = {
        top: `${position.top}px`,
        left: `${position.left}px`
      };
      showContextPlaceholderPopup.value = true;
      selectedContextPlaceholderIndex.value = 0;
    });
  } else {
    showContextPlaceholderPopup.value = false;
  }
};

// 
const handleContextTemplateInput = () => {
  if (contextPlaceholderPopupTimer) {
    clearTimeout(contextPlaceholderPopupTimer);
  }
  contextPlaceholderPopupTimer = setTimeout(() => {
    checkAndShowContextPlaceholderPopup();
  }, 50);
};

// 
const insertContextPlaceholder = (placeholderName: string, fromPopup: boolean = false) => {
  const textarea = getContextTemplateTextareaElement();
  if (!textarea) return;
  
  showContextPlaceholderPopup.value = false;
  contextPlaceholderPrefix.value = '';
  selectedContextPlaceholderIndex.value = 0;
  
  nextTick(() => {
    const cursorPos = textarea.selectionStart;
    const currentValue = formData.value.config.context_template || '';
    const textBeforeCursor = currentValue.substring(0, cursorPos);
    const textAfterCursor = currentValue.substring(cursorPos);
    
    //  {{ 
    if (fromPopup) {
      let lastOpenPos = -1;
      for (let i = textBeforeCursor.length - 1; i >= 1; i--) {
        if (textBeforeCursor[i] === '{' && textBeforeCursor[i - 1] === '{') {
          lastOpenPos = i - 1;
          break;
        }
      }
      
      if (lastOpenPos !== -1) {
        const textBeforeOpen = currentValue.substring(0, lastOpenPos);
        const newValue = textBeforeOpen + `{{${placeholderName}}}` + textAfterCursor;
        formData.value.config.context_template = newValue;
        
        nextTick(() => {
          const newCursorPos = textBeforeOpen.length + placeholderName.length + 4;
          textarea.setSelectionRange(newCursorPos, newCursorPos);
          textarea.focus();
        });
        return;
      }
    }
    
    // 
    const newValue = textBeforeCursor + `{{${placeholderName}}}` + textAfterCursor;
    formData.value.config.context_template = newValue;
    
    nextTick(() => {
      const newCursorPos = cursorPos + placeholderName.length + 4;
      textarea.setSelectionRange(newCursorPos, newCursorPos);
      textarea.focus();
    });
  });
};

//  textarea 
const getGenericTextareaElement = (type: 'rewriteSystem' | 'rewriteUser' | 'fallback'): HTMLTextAreaElement | null => {
  const refMap = {
    rewriteSystem: rewriteSystemTextareaRef,
    rewriteUser: rewriteUserTextareaRef,
    fallback: fallbackPromptTextareaRef,
  };
  const ref = refMap[type];
  if (ref.value) {
    if (ref.value.$el) {
      return ref.value.$el.querySelector('textarea');
    }
    if (ref.value instanceof HTMLTextAreaElement) {
      return ref.value;
    }
  }
  return null;
};

// 
const calculateGenericCursorPosition = (textarea: HTMLTextAreaElement, fieldValue: string) => {
  const cursorPos = textarea.selectionStart;
  const textBeforeCursor = fieldValue.substring(0, cursorPos);
  const lines = textBeforeCursor.split('\n');
  const currentLine = lines.length - 1;
  const currentLineText = lines[currentLine];
  
  const textareaRect = textarea.getBoundingClientRect();
  const style = window.getComputedStyle(textarea);
  const lineHeight = parseFloat(style.lineHeight) || 20;
  const paddingTop = parseFloat(style.paddingTop) || 0;
  const paddingLeft = parseFloat(style.paddingLeft) || 0;
  
  const span = document.createElement('span');
  span.style.font = style.font;
  span.style.visibility = 'hidden';
  span.style.position = 'absolute';
  span.style.whiteSpace = 'pre';
  span.textContent = currentLineText;
  document.body.appendChild(span);
  const textWidth = span.offsetWidth;
  document.body.removeChild(span);
  
  const scrollTop = textarea.scrollTop;
  const top = textareaRect.top + paddingTop + (currentLine * lineHeight) - scrollTop + lineHeight + 4;
  const scrollLeft = textarea.scrollLeft;
  const left = textareaRect.left + paddingLeft + textWidth - scrollLeft;
  
  return { top, left };
};

// 
const checkAndShowGenericPlaceholderPopup = (
  type: 'rewriteSystem' | 'rewriteUser' | 'fallback',
  popup: typeof rewriteSystemPopup,
  fieldKey: keyof typeof formData.value.config,
  filteredPlaceholders: PlaceholderDefinition[]
) => {
  const textarea = getGenericTextareaElement(type);
  if (!textarea) return;
  
  const cursorPos = textarea.selectionStart;
  const fieldValue = String(formData.value.config[fieldKey] || '');
  const textBeforeCursor = fieldValue.substring(0, cursorPos);
  
  let lastOpenPos = -1;
  for (let i = textBeforeCursor.length - 1; i >= 1; i--) {
    if (textBeforeCursor[i] === '{' && textBeforeCursor[i - 1] === '{') {
      const textAfterOpen = textBeforeCursor.substring(i + 1);
      if (!textAfterOpen.includes('}}')) {
        lastOpenPos = i - 1;
        break;
      }
    }
  }
  
  if (lastOpenPos === -1) {
    popup.value.show = false;
    popup.value.prefix = '';
    return;
  }
  
  const textAfterOpen = textBeforeCursor.substring(lastOpenPos + 2);
  popup.value.prefix = textAfterOpen;
  
  if (filteredPlaceholders.length > 0) {
    nextTick(() => {
      const position = calculateGenericCursorPosition(textarea, fieldValue);
      popup.value.style = {
        top: `${position.top}px`,
        left: `${position.left}px`
      };
      popup.value.show = true;
      popup.value.selectedIndex = 0;
    });
  } else {
    popup.value.show = false;
  }
};

// 
const handleRewriteSystemInput = () => {
  if (rewriteSystemPopup.value.timer) {
    clearTimeout(rewriteSystemPopup.value.timer);
  }
  rewriteSystemPopup.value.timer = setTimeout(() => {
    checkAndShowGenericPlaceholderPopup('rewriteSystem', rewriteSystemPopup, 'rewrite_prompt_system', filteredRewriteSystemPlaceholders.value);
  }, 50);
};

// 
const handleRewriteUserInput = () => {
  if (rewriteUserPopup.value.timer) {
    clearTimeout(rewriteUserPopup.value.timer);
  }
  rewriteUserPopup.value.timer = setTimeout(() => {
    checkAndShowGenericPlaceholderPopup('rewriteUser', rewriteUserPopup, 'rewrite_prompt_user', filteredRewriteUserPlaceholders.value);
  }, 50);
};

// 
const handleFallbackPromptInput = () => {
  if (fallbackPromptPopup.value.timer) {
    clearTimeout(fallbackPromptPopup.value.timer);
  }
  fallbackPromptPopup.value.timer = setTimeout(() => {
    checkAndShowGenericPlaceholderPopup('fallback', fallbackPromptPopup, 'fallback_prompt', filteredFallbackPlaceholders.value);
  }, 50);
};

// 
const insertGenericPlaceholder = (type: 'rewriteSystem' | 'rewriteUser' | 'fallback', placeholderName: string, fromPopup: boolean = false) => {
  const textarea = getGenericTextareaElement(type);
  if (!textarea) return;
  
  const popupMap = {
    rewriteSystem: rewriteSystemPopup,
    rewriteUser: rewriteUserPopup,
    fallback: fallbackPromptPopup,
  };
  const fieldKeyMap: Record<string, keyof typeof formData.value.config> = {
    rewriteSystem: 'rewrite_prompt_system',
    rewriteUser: 'rewrite_prompt_user',
    fallback: 'fallback_prompt',
  };
  
  const popup = popupMap[type];
  const fieldKey = fieldKeyMap[type];
  
  popup.value.show = false;
  popup.value.prefix = '';
  popup.value.selectedIndex = 0;
  
  nextTick(() => {
    const cursorPos = textarea.selectionStart;
    const currentValue = String(formData.value.config[fieldKey] || '');
    const textBeforeCursor = currentValue.substring(0, cursorPos);
    const textAfterCursor = currentValue.substring(cursorPos);
    
    //  {{ 
    if (fromPopup) {
      let lastOpenPos = -1;
      for (let i = textBeforeCursor.length - 1; i >= 1; i--) {
        if (textBeforeCursor[i] === '{' && textBeforeCursor[i - 1] === '{') {
          lastOpenPos = i - 1;
          break;
        }
      }
      
      if (lastOpenPos !== -1) {
        const textBeforeOpen = currentValue.substring(0, lastOpenPos);
        const newValue = textBeforeOpen + `{{${placeholderName}}}` + textAfterCursor;
        (formData.value.config as any)[fieldKey] = newValue;
        
        nextTick(() => {
          const newCursorPos = textBeforeOpen.length + placeholderName.length + 4;
          textarea.setSelectionRange(newCursorPos, newCursorPos);
          textarea.focus();
        });
        return;
      }
    }
    
    // 
    const newValue = textBeforeCursor + `{{${placeholderName}}}` + textAfterCursor;
    (formData.value.config as any)[fieldKey] = newValue;
    
    nextTick(() => {
      const newCursorPos = cursorPos + placeholderName.length + 4;
      textarea.setSelectionRange(newCursorPos, newCursorPos);
      textarea.focus();
    });
  });
};

//  textarea 
const setupContextTemplateEventListeners = () => {
  nextTick(() => {
    const textarea = getContextTemplateTextareaElement();
    if (textarea) {
      textarea.addEventListener('keydown', (e: KeyboardEvent) => {
        if (showContextPlaceholderPopup.value && filteredContextPlaceholders.value.length > 0) {
          if (e.key === 'ArrowDown') {
            e.preventDefault();
            e.stopPropagation();
            if (selectedContextPlaceholderIndex.value < filteredContextPlaceholders.value.length - 1) {
              selectedContextPlaceholderIndex.value++;
            } else {
              selectedContextPlaceholderIndex.value = 0;
            }
          } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            e.stopPropagation();
            if (selectedContextPlaceholderIndex.value > 0) {
              selectedContextPlaceholderIndex.value--;
            } else {
              selectedContextPlaceholderIndex.value = filteredContextPlaceholders.value.length - 1;
            }
          } else if (e.key === 'Enter' || e.key === 'Tab') {
            e.preventDefault();
            e.stopPropagation();
            const selected = filteredContextPlaceholders.value[selectedContextPlaceholderIndex.value];
            if (selected) {
              insertContextPlaceholder(selected.name, true);
            }
          } else if (e.key === 'Escape') {
            e.preventDefault();
            e.stopPropagation();
            showContextPlaceholderPopup.value = false;
            contextPlaceholderPrefix.value = '';
          }
        }
      }, true);
    }
  });
};

//  textarea 
const setupTextareaEventListeners = () => {
  nextTick(() => {
    const textarea = getTextareaElement();
    if (textarea) {
      textarea.addEventListener('keydown', (e: KeyboardEvent) => {
        if (showPlaceholderPopup.value && filteredPlaceholders.value.length > 0) {
          if (e.key === 'ArrowDown') {
            e.preventDefault();
            e.stopPropagation();
            if (selectedPlaceholderIndex.value < filteredPlaceholders.value.length - 1) {
              selectedPlaceholderIndex.value++;
            } else {
              selectedPlaceholderIndex.value = 0;
            }
          } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            e.stopPropagation();
            if (selectedPlaceholderIndex.value > 0) {
              selectedPlaceholderIndex.value--;
            } else {
              selectedPlaceholderIndex.value = filteredPlaceholders.value.length - 1;
            }
          } else if (e.key === 'Enter' || e.key === 'Tab') {
            e.preventDefault();
            e.stopPropagation();
            const selected = filteredPlaceholders.value[selectedPlaceholderIndex.value];
            if (selected) {
              insertPlaceholder(selected.name, true);
            }
          } else if (e.key === 'Escape') {
            e.preventDefault();
            e.stopPropagation();
            showPlaceholderPopup.value = false;
            placeholderPrefix.value = '';
          }
        }
      }, true);
    }
  });
};

//  textarea 
const setupGenericTextareaEventListeners = (
  type: 'rewriteSystem' | 'rewriteUser' | 'fallback',
  popup: typeof rewriteSystemPopup,
  filteredPlaceholders: () => PlaceholderDefinition[]
) => {
  nextTick(() => {
    const textarea = getGenericTextareaElement(type);
    if (textarea) {
      textarea.addEventListener('keydown', (e: KeyboardEvent) => {
        const filtered = filteredPlaceholders();
        if (popup.value.show && filtered.length > 0) {
          if (e.key === 'ArrowDown') {
            e.preventDefault();
            e.stopPropagation();
            if (popup.value.selectedIndex < filtered.length - 1) {
              popup.value.selectedIndex++;
            } else {
              popup.value.selectedIndex = 0;
            }
          } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            e.stopPropagation();
            if (popup.value.selectedIndex > 0) {
              popup.value.selectedIndex--;
            } else {
              popup.value.selectedIndex = filtered.length - 1;
            }
          } else if (e.key === 'Enter' || e.key === 'Tab') {
            e.preventDefault();
            e.stopPropagation();
            const selected = filtered[popup.value.selectedIndex];
            if (selected) {
              insertGenericPlaceholder(type, selected.name, true);
            }
          } else if (e.key === 'Escape') {
            e.preventDefault();
            e.stopPropagation();
            popup.value.show = false;
            popup.value.prefix = '';
          }
        }
      }, true);
    }
  });
};

// 
const handlePlaceholderClick = (type: 'system' | 'context' | 'rewriteSystem' | 'rewriteUser' | 'fallback', placeholderName: string) => {
  if (type === 'system') {
    insertPlaceholder(placeholderName);
  } else if (type === 'context') {
    insertContextPlaceholder(placeholderName);
  } else {
    insertGenericPlaceholder(type, placeholderName);
  }
};

//  visible 
watch(() => props.visible, (val) => {
  if (val) {
    nextTick(() => {
      setupTextareaEventListeners();
      setupContextTemplateEventListeners();
      setupGenericTextareaEventListeners('rewriteSystem', rewriteSystemPopup, () => filteredRewriteSystemPlaceholders.value);
      setupGenericTextareaEventListeners('rewriteUser', rewriteUserPopup, () => filteredRewriteUserPlaceholders.value);
      setupGenericTextareaEventListeners('fallback', fallbackPromptPopup, () => filteredFallbackPlaceholders.value);
    });
  }
});

// 
const handleSystemPromptTemplateSelect = (template: string) => {
  formData.value.config.system_prompt = template;
};

const handleContextTemplateSelect = (template: string) => {
  formData.value.config.context_template = template;
};

const handleRewriteSystemTemplateSelect = (template: string) => {
  formData.value.config.rewrite_prompt_system = template;
};

const handleRewriteUserTemplateSelect = (template: string) => {
  formData.value.config.rewrite_prompt_user = template;
};

const handleFallbackResponseTemplateSelect = (template: string) => {
  formData.value.config.fallback_response = template;
};

const handleFallbackPromptTemplateSelect = (template: string) => {
  formData.value.config.fallback_prompt = template;
};

// ：
const hasPlaceholder = (text: string | undefined, placeholder: string): boolean => {
  if (!text) return false;
  return text.includes(`{{${placeholder}}}`);
};

const handleSave = async () => {
  // （）
  if (!isBuiltinAgent.value) {
    if (!formData.value.name || !formData.value.name.trim()) {
      MessagePlugin.error(t('agent.editor.nameRequired'));
      currentSection.value = 'basic';
      return;
    }

    // 
    if (!formData.value.config.system_prompt || !formData.value.config.system_prompt.trim()) {
      MessagePlugin.error(t('agent.editor.systemPromptRequired'));
      currentSection.value = 'basic';
      return;
    }

    // 
    if (!isAgentMode.value && (!formData.value.config.context_template || !formData.value.config.context_template.trim())) {
      MessagePlugin.error(t('agent.editor.contextTemplateRequired'));
      currentSection.value = 'basic';
      return;
    }
  }

  // （ + ）
  if (!isAgentMode.value && hasKnowledgeBase.value) {
    const contextTemplate = formData.value.config.context_template || '';
    if (!hasPlaceholder(contextTemplate, 'contexts')) {
      MessagePlugin.error(t('agent.editor.contextsMissing') || 'When Knowledge Base is enabled, context template must include {{contexts}} placeholder');
      currentSection.value = 'basic';
      return;
    }
    if (!hasPlaceholder(contextTemplate, 'query')) {
      MessagePlugin.error(t('agent.editor.queryMissingInContext') || 'Context template must include {{query}} placeholder');
      currentSection.value = 'basic';
      return;
    }
  }

  // （Agent  + ）
  if (isAgentMode.value && hasKnowledgeBase.value) {
    const systemPrompt = formData.value.config.system_prompt || '';
    if (!hasPlaceholder(systemPrompt, 'knowledge_bases')) {
      MessagePlugin.warning(t('agent.editor.knowledgeBasesMissing') || 'It is recommended to include {{knowledge_bases}} placeholder in system prompt so the model knows available knowledge bases');
    }
  }

  // （ + ）
  if (!isAgentMode.value && formData.value.config.multi_turn_enabled && formData.value.config.enable_rewrite) {
    const rewritePrompt = formData.value.config.rewrite_prompt_user || '';
    // 
    if (rewritePrompt.trim()) {
      if (!hasPlaceholder(rewritePrompt, 'query')) {
        MessagePlugin.error(t('agent.editor.queryMissingInRewrite') || 'Rewrite user prompt must include {{query}} placeholder');
        currentSection.value = 'conversation';
        return;
      }
      if (!hasPlaceholder(rewritePrompt, 'conversation')) {
        MessagePlugin.error(t('agent.editor.conversationMissing') || 'Rewrite user prompt must include {{conversation}} placeholder');
        currentSection.value = 'conversation';
        return;
      }
    }
  }

  // （）
  if (!isAgentMode.value && formData.value.config.fallback_strategy === 'model') {
    const fallbackPrompt = formData.value.config.fallback_prompt || '';
    // 
    if (fallbackPrompt.trim() && !hasPlaceholder(fallbackPrompt, 'query')) {
      MessagePlugin.error(t('agent.editor.queryMissingInFallback') || 'Fallback prompt must include {{query}} placeholder');
      currentSection.value = 'retrieval';
      return;
    }
  }

  if (!formData.value.config.model_id) {
    MessagePlugin.error(t('agent.editor.modelRequired'));
    currentSection.value = 'model';
    return;
  }

  //  ReRank （）
  if (needsRerankModel.value && !formData.value.config.rerank_model_id) {
    MessagePlugin.error(t('agent.editor.rerankModelRequired'));
    currentSection.value = 'knowledge';
    return;
  }

  // 
  if (formData.value.config.suggested_prompts) {
    formData.value.config.suggested_prompts = formData.value.config.suggested_prompts.filter((p: string) => p.trim() !== '');
  }

  saving.value = true;
  try {
    if (props.mode === 'create') {
      await createAgent(formData.value);
      MessagePlugin.success(t('agent.messages.created'));
    } else {
      await updateAgent(formData.value.id, formData.value);
      MessagePlugin.success(t('agent.messages.updated'));
    }
    emit('success');
    handleClose();
  } catch (e: any) {
    MessagePlugin.error(e?.message || t('agent.messages.saveFailed'));
  } finally {
    saving.value = false;
  }
};
</script>

<style scoped lang="less">
// 
.settings-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  backdrop-filter: blur(4px);
}

.settings-modal {
  position: relative;
  width: 90vw;
  max-width: 1100px;
  height: 85vh;
  max-height: 750px;
  background: #fff;
  border-radius: 12px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.12);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.close-btn {
  position: absolute;
  top: 20px;
  right: 20px;
  width: 32px;
  height: 32px;
  border: none;
  background: #f5f5f5;
  border-radius: 6px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #666;
  transition: all 0.2s ease;
  z-index: 10;

  &:hover {
    background: #e5e5e5;
    color: #000;
  }
}

.settings-container {
  display: flex;
  height: 100%;
  overflow: hidden;
}

.settings-sidebar {
  width: 200px;
  background: #fafafa;
  border-right: 1px solid #e5e5e5;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}

.sidebar-header {
  padding: 24px 20px;
  border-bottom: 1px solid #e5e5e5;
}

.sidebar-title {
  margin: 0;
  font-family: "PingFang SC";
  font-size: 18px;
  font-weight: 600;
  color: #000000e6;
}

.settings-nav {
  flex: 1;
  padding: 12px 8px;
  overflow-y: auto;
}

.nav-item {
  display: flex;
  align-items: center;
  padding: 10px 12px;
  margin-bottom: 4px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s ease;
  font-family: "PingFang SC";
  font-size: 14px;
  color: #00000099;

  &:hover {
    background: #f0f0f0;
  }

  &.active {
    background: #6366f11a;
    color: #6366f1;
    font-weight: 500;
  }
}

.nav-icon {
  margin-right: 8px;
  font-size: 18px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.nav-label {
  flex: 1;
}

.settings-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.content-wrapper {
  flex: 1;
  overflow-y: auto;
  padding: 24px 32px;
}

.section {
  width: 100%;
}

//  section-header 
.section-header {
  margin-bottom: 32px;

  h2 {
    font-size: 20px;
    font-weight: 600;
    color: #333333;
    margin: 0 0 8px 0;
  }

  .section-description {
    font-size: 14px;
    color: #666666;
    margin: 0;
    line-height: 1.5;
  }
}

//  settings-group 
.settings-group {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.setting-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  padding: 20px 0;
  border-bottom: 1px solid #e5e7eb;

  &:last-child {
    border-bottom: none;
  }

  &.setting-row-vertical {
    flex-direction: column;
    gap: 12px;
    
    .setting-info {
      max-width: 100%;
      padding-right: 0;
    }
  }
}

.setting-info {
  flex: 1;
  max-width: 55%;
  padding-right: 24px;

  &.full-width {
    max-width: 100%;
    padding-right: 0;
  }

  .setting-info-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 4px;
    
    label {
      margin-bottom: 0;
    }
  }

  label {
    font-size: 15px;
    font-weight: 500;
    color: #333333;
    display: block;
    margin-bottom: 4px;

    .required {
      color: #fa5151;
      margin-left: 2px;
    }
  }

  .desc {
    font-size: 13px;
    color: #666666;
    margin: 0;
    line-height: 1.5;
  }
}

.setting-control {
  flex-shrink: 0;
  min-width: 360px;
  display: flex;
  justify-content: flex-end;
  align-items: flex-start;

  &.setting-control-full {
    width: 100%;
    min-width: 100%;
    justify-content: flex-start;
  }

  //  select  input 
  :deep(.t-select),
  :deep(.t-input),
  :deep(.t-textarea) {
    width: 100%;
  }

  :deep(.t-input-number) {
    width: 120px;
  }
}

// 
.name-input-wrapper {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;

  .name-input {
    flex: 1;
  }
}

.settings-footer {
  padding: 16px 32px;
  border-top: 1px solid #e5e5e5;
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  flex-shrink: 0;
}

// 
.mode-hint {
  display: flex;
  align-items: center;
  padding: 10px 14px;
  background: #f0faf5;
  border-radius: 6px;
  border: 1px solid #d4f0e2;
  color: #6366f1;
  font-size: 13px;
  line-height: 1.5;
}

// 
.modal-enter-active,
.modal-leave-active {
  transition: all 0.3s ease;
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;

  .settings-modal {
    transform: scale(0.95);
  }
}

// Slider 
.slider-wrapper {
  display: flex;
  align-items: center;
  gap: 16px;
  width: 100%;

  :deep(.t-slider) {
    flex: 1;
  }
}

.slider-value {
  width: 40px;
  text-align: right;
  font-family: monospace;
  font-size: 14px;
  color: #333;
}

// 
.suggested-prompts-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}

.prompt-item {
  display: flex;
  align-items: center;
  gap: 8px;

  :deep(.t-input) {
    flex: 1;
  }
}

// Radio-group ，
:deep(.t-radio-group) {
  .t-radio-group--filled {
    background: #f5f5f5;
  }
  .t-radio-button {
    border-color: #d9d9d9;

    &:hover:not(.t-is-disabled) {
      border-color: #6366f1;
      color: #6366f1;
    }

    &.t-is-checked {
      background: #6366f1;
      border-color: #6366f1;
      color: #fff;

      &:hover:not(.t-is-disabled) {
        background: #4338ca;
        border-color: #4338ca;
        color: #fff;
      }
    }

    // 
    &.t-is-disabled {
      background: #f5f5f5;
      border-color: #d9d9d9;
      color: #00000040;
      cursor: not-allowed;
      opacity: 0.6;

      &.t-is-checked {
        background: #f0f0f0;
        border-color: #d9d9d9;
        color: #00000066;
      }
    }
  }
}

// 
.tools-checkbox-group {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
  width: 100%;
}

.tool-checkbox-item {
  display: flex;
  align-items: flex-start;
  padding: 12px 16px;
  background: #fafafa;
  border-radius: 8px;
  border: 1px solid #e5e7eb;
  transition: all 0.2s ease;

  &:hover {
    border-color: #6366f1;
    background: #f0faf5;
  }

  :deep(.t-checkbox__input) {
    margin-top: 2px;
  }

  :deep(.t-checkbox__label) {
    flex: 1;
  }
}

.tool-item-content {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.tool-name {
  font-size: 14px;
  font-weight: 500;
  color: #333;
}

.tool-desc {
  font-size: 12px;
  color: #666;
  line-height: 1.5;
}

.tool-disabled-hint {
  font-size: 11px;
  color: #f5a623;
  font-style: italic;
}

.tool-disabled {
  opacity: 0.6;
  
  .tool-name, .tool-desc {
    color: #999;
  }
}

// Checkbox 
:deep(.t-checkbox) {
  &.t-is-checked {
    .t-checkbox__input {
      border-color: #6366f1;
      background-color: #6366f1;
    }
  }
  
  &:hover:not(.t-is-disabled) {
    .t-checkbox__input {
      border-color: #6366f1;
    }
  }
}

// Switch 
:deep(.t-switch) {
  &.t-is-checked {
    background-color: #6366f1;
    
    &:hover:not(.t-is-disabled) {
      background-color: #4338ca;
    }
  }
}

// Slider 
:deep(.t-slider) {
  .t-slider__track {
    background-color: #6366f1;
  }
  
  .t-slider__button {
    border-color: #6366f1;
  }
}

// Button 
:deep(.t-button--theme-primary) {
  background-color: #6366f1;
  border-color: #6366f1;
  
  &:hover:not(.t-is-disabled) {
    background-color: #4338ca;
    border-color: #4338ca;
  }
}

// Input/Select focus 
:deep(.t-input),
:deep(.t-textarea),
:deep(.t-select) {
  &.t-is-focused,
  &:focus-within {
    border-color: #6366f1;
    box-shadow: 0 0 0 2px rgba(7, 192, 95, 0.1);
  }
}

// textarea 
.textarea-with-template {
  position: relative;
  width: 100%;
}

// 
.system-prompt-textarea {
  width: 100%;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 13px;

  :deep(textarea) {
    resize: vertical !important;
    min-height: 200px;
  }
}

// 
.placeholder-tags {
  margin-top: 6px;
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  line-height: 1.4;
  overflow-x: auto;
  white-space: nowrap;
  padding-bottom: 4px;
  
  // 
  scrollbar-width: thin;
  &::-webkit-scrollbar {
    height: 4px;
  }
  &::-webkit-scrollbar-thumb {
    background: rgba(0, 0, 0, 0.1);
    border-radius: 2px;
  }

  .placeholder-label {
    color: var(--td-text-color-secondary, #666);
    flex-shrink: 0;
  }

  .placeholder-hint {
    color: var(--td-text-color-placeholder, #999);
    font-size: 11px;
    user-select: none;
    flex-shrink: 0;
  }

  .placeholder-tag {
    display: inline-flex;
    align-items: center;
    padding: 1px 5px;
    border-radius: 3px;
    font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
    font-size: 11px;
    color: var(--td-text-color-primary, #333);
    background-color: var(--td-bg-color-secondarycontainer, #f3f3f3);
    cursor: pointer;
    transition: all 0.2s;
    user-select: none;
    border: 1px solid transparent;
    flex-shrink: 0;

    &:hover {
      color: var(--td-brand-color, #0052d9);
      background-color: var(--td-brand-color-light, #ecf2fe);
      border-color: var(--td-brand-color-focus, #d0e0fd);
    }

    &:active {
      background-color: var(--td-brand-color-focus, #d0e0fd);
    }
  }
}

.placeholder-popup-wrapper {
  position: fixed;
  z-index: 10001;
  pointer-events: auto;
}

.placeholder-popup {
  background: var(--td-bg-color-container, #fff);
  border: 1px solid var(--td-component-stroke, #e5e7eb);
  border-radius: 6px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
  max-width: 320px;
  max-height: 240px;
  overflow-y: auto;
  padding: 4px;
}

.placeholder-item {
  padding: 6px 10px;
  cursor: pointer;
  transition: background-color 0.15s;
  border-radius: 4px;

  &:hover,
  &.active {
    background-color: var(--td-bg-color-container-hover, #f5f7fa);
  }

  .placeholder-name {
    margin-bottom: 2px;

    code {
      background: var(--td-bg-color-container-hover, #f5f7fa);
      padding: 2px 5px;
      border-radius: 3px;
      font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
      font-size: 11px;
      color: var(--td-brand-color, #0052d9);
    }
  }

  .placeholder-desc {
    font-size: 11px;
    color: var(--td-text-color-secondary, #666);
  }
}

// 
.builtin-agent-notice {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: #fff7e6;
  border: 1px solid #ffd591;
  border-radius: 8px;
  margin-bottom: 16px;
  color: #d46b08;
  font-size: 14px;

  .t-icon {
    font-size: 16px;
    flex-shrink: 0;
  }
}

// 
.builtin-avatar {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: 12px;
  flex-shrink: 0;
  
  &.normal {
    background: linear-gradient(135deg, rgba(7, 192, 95, 0.15) 0%, rgba(7, 192, 95, 0.08) 100%);
    color: #4f46e5;
  }
  
  &.agent {
    background: linear-gradient(135deg, rgba(124, 77, 255, 0.15) 0%, rgba(124, 77, 255, 0.08) 100%);
    color: #7c4dff;
  }
}

// 
.prompt-toggle {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 12px;

  .prompt-toggle-label {
    font-size: 13px;
    color: #666;
  }
}

// 
.prompt-disabled-hint {
  color: #999;
  font-size: 13px;
  font-style: italic;
  padding: 12px 16px;
  background: #f5f5f5;
  border-radius: 6px;
}

// Tabs
.system-prompt-tabs {
  width: 100%;

  .prompt-variant-tabs {
    :deep(.t-tabs__nav) {
      margin-bottom: 12px;
    }
  }
}

// 
.kb-option-item {
  display: flex;
  align-items: center;
  gap: 6px;
}

.kb-option-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  font-size: 16px;
  
  // Document KB - Greenish
  &.doc-icon {
    color: #818cf8;
  }
  
  // FAQ KB - Blueish
  &.faq-icon {
    color: #0052d9;
  }
}

.kb-option-label {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.kb-option-count {
  flex-shrink: 0;
  font-size: 12px;
  color: #999;
}

// FAQ 
.faq-strategy-section {
  margin-top: 24px;
  padding: 16px;
  background: rgba(0, 82, 217, 0.04);
  border: 1px solid rgba(0, 82, 217, 0.15);
  border-radius: 8px;
}

.faq-strategy-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  font-size: 14px;
  font-weight: 600;
  color: #0052d9;
  
  .faq-icon {
    font-size: 18px;
  }
  
  .help-icon {
    font-size: 14px;
    color: #999;
    cursor: help;
  }
}

.faq-strategy-section .setting-row {
  padding: 12px 0;
  border-bottom: 1px solid rgba(0, 82, 217, 0.1);
  
  &:last-child {
    border-bottom: none;
    padding-bottom: 0;
  }
  
  &:first-of-type {
    padding-top: 0;
  }
}
</style>
