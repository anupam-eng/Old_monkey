import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { UserInfo, TenantInfo, KnowledgeBaseInfo } from '@/api/auth'
import type { TenantInfo as TenantInfoFromAPI } from '@/api/tenant'
import i18n from '@/i18n'

export const useAuthStore = defineStore('auth', () => {
  // 
  const user = ref<UserInfo | null>(null)
  const tenant = ref<TenantInfo | null>(null)
  const token = ref<string>('')
  const refreshToken = ref<string>('')
  const knowledgeBases = ref<KnowledgeBaseInfo[]>([])
  const currentKnowledgeBase = ref<KnowledgeBaseInfo | null>(null)
  const selectedTenantId = ref<number | null>(null)
  const selectedTenantName = ref<string | null>(null)
  const allTenants = ref<TenantInfoFromAPI[]>([])

  // 
  const isLoggedIn = computed(() => {
    return !!token.value && !!user.value
  })

  const hasValidTenant = computed(() => {
    return !!tenant.value && !!tenant.value.api_key
  })

  const currentTenantId = computed(() => {
    return tenant.value?.id || ''
  })

  const currentUserId = computed(() => {
    return user.value?.id || ''
  })

  const canAccessAllTenants = computed(() => {
    return user.value?.can_access_all_tenants || false
  })

  const effectiveTenantId = computed(() => {
    // ，ID，ID
    return selectedTenantId.value || (tenant.value?.id ? Number(tenant.value.id) : null)
  })

  // 
  const setUser = (userData: UserInfo) => {
    user.value = userData
    // localStorage
    localStorage.setItem('old-monk_user', JSON.stringify(userData))
  }

  const setTenant = (tenantData: TenantInfo) => {
    tenant.value = tenantData
    // localStorage
    localStorage.setItem('old-monk_tenant', JSON.stringify(tenantData))
  }

  const setToken = (tokenValue: string) => {
    token.value = tokenValue
    localStorage.setItem('old-monk_token', tokenValue)
  }

  const setRefreshToken = (refreshTokenValue: string) => {
    refreshToken.value = refreshTokenValue
    localStorage.setItem('old-monk_refresh_token', refreshTokenValue)
  }

  const setKnowledgeBases = (kbList: KnowledgeBaseInfo[]) => {
    // 
    knowledgeBases.value = Array.isArray(kbList) ? kbList : []
    localStorage.setItem('old-monk_knowledge_bases', JSON.stringify(knowledgeBases.value))
  }

  const setCurrentKnowledgeBase = (kb: KnowledgeBaseInfo | null) => {
    currentKnowledgeBase.value = kb
    if (kb) {
      localStorage.setItem('old-monk_current_kb', JSON.stringify(kb))
    } else {
      localStorage.removeItem('old-monk_current_kb')
    }
  }

  const setSelectedTenant = (tenantId: number | null, tenantName: string | null = null) => {
    selectedTenantId.value = tenantId
    selectedTenantName.value = tenantName
    if (tenantId !== null) {
      localStorage.setItem('old-monk_selected_tenant_id', String(tenantId))
      if (tenantName) {
        localStorage.setItem('old-monk_selected_tenant_name', tenantName)
      }
    } else {
      localStorage.removeItem('old-monk_selected_tenant_id')
      localStorage.removeItem('old-monk_selected_tenant_name')
    }
  }

  const setAllTenants = (tenants: TenantInfoFromAPI[]) => {
    allTenants.value = tenants
  }

  const getSelectedTenant = () => {
    return selectedTenantId.value
  }


  const logout = () => {
    // 
    user.value = null
    tenant.value = null
    token.value = ''
    refreshToken.value = ''
    knowledgeBases.value = []
    currentKnowledgeBase.value = null
    selectedTenantId.value = null
    selectedTenantName.value = null
    allTenants.value = []

    // localStorage
    localStorage.removeItem('old-monk_user')
    localStorage.removeItem('old-monk_tenant')
    localStorage.removeItem('old-monk_token')
    localStorage.removeItem('old-monk_refresh_token')
    localStorage.removeItem('old-monk_knowledge_bases')
    localStorage.removeItem('old-monk_current_kb')
    localStorage.removeItem('old-monk_selected_tenant_id')
    localStorage.removeItem('old-monk_selected_tenant_name')

  }

  const initFromStorage = () => {
    // localStorage
    const storedUser = localStorage.getItem('old-monk_user')
    const storedTenant = localStorage.getItem('old-monk_tenant')
    const storedToken = localStorage.getItem('old-monk_token')
    const storedRefreshToken = localStorage.getItem('old-monk_refresh_token')
    const storedKnowledgeBases = localStorage.getItem('old-monk_knowledge_bases')
    const storedCurrentKb = localStorage.getItem('old-monk_current_kb')
    const storedSelectedTenantId = localStorage.getItem('old-monk_selected_tenant_id')
    const storedSelectedTenantName = localStorage.getItem('old-monk_selected_tenant_name')

    if (storedUser) {
      try {
        user.value = JSON.parse(storedUser)
      } catch (e) {
        console.error(i18n.global.t('authStore.errors.parseUserFailed'), e)
      }
    }

    if (storedTenant) {
      try {
        tenant.value = JSON.parse(storedTenant)
      } catch (e) {
        console.error(i18n.global.t('authStore.errors.parseTenantFailed'), e)
      }
    }

    if (storedToken) {
      token.value = storedToken
    }

    if (storedRefreshToken) {
      refreshToken.value = storedRefreshToken
    }

    if (storedKnowledgeBases) {
      try {
        const parsed = JSON.parse(storedKnowledgeBases)
        knowledgeBases.value = Array.isArray(parsed) ? parsed : []
      } catch (e) {
        console.error(i18n.global.t('authStore.errors.parseKnowledgeBasesFailed'), e)
        knowledgeBases.value = []
      }
    }

    if (storedCurrentKb) {
      try {
        currentKnowledgeBase.value = JSON.parse(storedCurrentKb)
      } catch (e) {
        console.error(i18n.global.t('authStore.errors.parseCurrentKnowledgeBaseFailed'), e)
      }
    }

    if (storedSelectedTenantId) {
      try {
        selectedTenantId.value = Number(storedSelectedTenantId)
        if (storedSelectedTenantName) {
          selectedTenantName.value = storedSelectedTenantName
        }
      } catch (e) {
        console.error('Failed to parse selected tenant ID', e)
        selectedTenantId.value = null
        selectedTenantName.value = null
      }
    }
  }

  // localStorage
  initFromStorage()

  return {
    // 
    user,
    tenant,
    token,
    refreshToken,
    knowledgeBases,
    currentKnowledgeBase,
    selectedTenantId,
    selectedTenantName,
    allTenants,
    
    // 
    isLoggedIn,
    hasValidTenant,
    currentTenantId,
    currentUserId,
    canAccessAllTenants,
    effectiveTenantId,
    
    // 
    setUser,
    setTenant,
    setToken,
    setRefreshToken,
    setKnowledgeBases,
    setCurrentKnowledgeBase,
    setSelectedTenant,
    setAllTenants,
    getSelectedTenant,
    logout,
    initFromStorage
  }
})