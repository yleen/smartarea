// 设置状态管理
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useSettingsStore = defineStore('settings', () => {
  // 侧边栏折叠状态
  const sidebarCollapse = ref(false)
  
  // 缓存的视图组件名称列表
  const cachedViews = ref<string[]>([])
  
  // 主题设置
  const theme = ref<'light' | 'dark'>('light')
  
  // 语言设置
  const language = ref<'zh-CN' | 'en'>('zh-CN')
  
  // 布局设置
  const layout = ref({
    showBreadcrumb: true,
    showTagsView: true,
    fixedHeader: true,
    sidebarLogo: true
  })
  
  // 计算属性
  const isDark = computed(() => theme.value === 'dark')
  
  // Actions
  const toggleSidebar = () => {
    sidebarCollapse.value = !sidebarCollapse.value
  }
  
  const setSidebarCollapse = (collapse: boolean) => {
    sidebarCollapse.value = collapse
  }
  
  const addCachedView = (viewName: string) => {
    if (!cachedViews.value.includes(viewName)) {
      cachedViews.value.push(viewName)
    }
  }
  
  const removeCachedView = (viewName: string) => {
    const index = cachedViews.value.indexOf(viewName)
    if (index > -1) {
      cachedViews.value.splice(index, 1)
    }
  }
  
  const clearCachedViews = () => {
    cachedViews.value = []
  }
  
  const setTheme = (newTheme: 'light' | 'dark') => {
    theme.value = newTheme
    // 应用主题到文档
    document.documentElement.setAttribute('data-theme', newTheme)
  }
  
  const setLanguage = (lang: 'zh-CN' | 'en') => {
    language.value = lang
  }
  
  const updateLayout = (layoutConfig: Partial<typeof layout.value>) => {
    layout.value = { ...layout.value, ...layoutConfig }
  }
  
  // 持久化设置到localStorage
  const saveSettings = () => {
    const settings = {
      sidebarCollapse: sidebarCollapse.value,
      theme: theme.value,
      language: language.value,
      layout: layout.value
    }
    localStorage.setItem('app-settings', JSON.stringify(settings))
  }
  
  // 从localStorage恢复设置
  const loadSettings = () => {
    try {
      const saved = localStorage.getItem('app-settings')
      if (saved) {
        const settings = JSON.parse(saved)
        sidebarCollapse.value = settings.sidebarCollapse ?? false
        theme.value = settings.theme ?? 'light'
        language.value = settings.language ?? 'zh-CN'
        layout.value = { ...layout.value, ...settings.layout }
        
        // 应用主题
        setTheme(theme.value)
      }
    } catch (error) {
      console.error('加载设置失败:', error)
    }
  }
  
  // 重置所有设置
  const resetSettings = () => {
    sidebarCollapse.value = false
    cachedViews.value = []
    theme.value = 'light'
    language.value = 'zh-CN'
    layout.value = {
      showBreadcrumb: true,
      showTagsView: true,
      fixedHeader: true,
      sidebarLogo: true
    }
    
    localStorage.removeItem('app-settings')
    setTheme('light')
  }
  
  return {
    // State
    sidebarCollapse,
    cachedViews,
    theme,
    language,
    layout,
    
    // Getters
    isDark,
    
    // Actions
    toggleSidebar,
    setSidebarCollapse,
    addCachedView,
    removeCachedView,
    clearCachedViews,
    setTheme,
    setLanguage,
    updateLayout,
    saveSettings,
    loadSettings,
    resetSettings
  }
})
