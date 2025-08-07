<script setup>
import { reactive, onMounted } from 'vue'
import { 
  GetFavorites,
  GetRecent,
  AddFavorite,
  RemoveFavorite,
  AddRecent
} from '../../wailsjs/go/main/App'

// 导入工具组件
import Base64Tool from './tools/Base64Tool.vue'
import URLTool from './tools/URLTool.vue'
import HTMLTool from './tools/HTMLTool.vue'
import JWTTool from './tools/JWTTool.vue'
import JSONTool from './tools/JSONTool.vue'
import XMLTool from './tools/XMLTool.vue'
import SQLTool from './tools/SQLTool.vue'
import UUIDTool from './tools/UUIDTool.vue'
import HashTool from './tools/HashTool.vue'
import PasswordTool from './tools/PasswordTool.vue'
import LoremTool from './tools/LoremTool.vue'
import TimestampTool from './tools/TimestampTool.vue'
import ColorTool from './tools/ColorTool.vue'
import NumberBaseTool from './tools/NumberBaseTool.vue'
import RegexTool from './tools/RegexTool.vue'
import TextCompareTool from './tools/TextCompareTool.vue'
import MarkdownTool from './tools/MarkdownTool.vue'
import ImageBase64Tool from './tools/ImageBase64Tool.vue'

// 工具分类
const categories = [
  { id: 'encoders-decoders', name: '编码/解码', icon: 'code', tools: [
    { id: 'base64', name: 'Base64', icon: 'code', component: Base64Tool },
    { id: 'url', name: 'URL', icon: 'link', component: URLTool },
    { id: 'html', name: 'HTML', icon: 'html', component: HTMLTool },
    { id: 'jwt', name: 'JWT', icon: 'vpn_key', component: JWTTool },
    { id: 'image-base64', name: '图片转Base64', icon: 'image', component: ImageBase64Tool }
  ]},
  { id: 'formatters', name: '格式化', icon: 'format_align_left', tools: [
    { id: 'json', name: 'JSON', icon: 'data_object', component: JSONTool },
    { id: 'xml', name: 'XML', icon: 'code', component: XMLTool },
    { id: 'sql', name: 'SQL', icon: 'storage', component: SQLTool }
  ]},
  { id: 'generators', name: '生成器', icon: 'auto_fix_high', tools: [
    { id: 'uuid', name: 'UUID', icon: 'key', component: UUIDTool },
    { id: 'hash', name: '哈希', icon: 'tag', component: HashTool },
    { id: 'password', name: '密码', icon: 'password', component: PasswordTool },
    { id: 'lorem', name: 'Lorem Ipsum', icon: 'text_fields', component: LoremTool }
  ]},
  { id: 'converters', name: '转换器', icon: 'swap_horiz', tools: [
    { id: 'timestamp', name: '时间戳', icon: 'schedule', component: TimestampTool },
    { id: 'color', name: '颜色', icon: 'palette', component: ColorTool },
    { id: 'number-base', name: '进制转换', icon: 'numbers', component: NumberBaseTool }
  ]},
  { id: 'text-tools', name: '文本工具', icon: 'text_fields', tools: [
    { id: 'regex', name: '正则表达式', icon: 'find_replace', component: RegexTool },
    { id: 'text-compare', name: '文本比较', icon: 'compare', component: TextCompareTool },
    { id: 'markdown', name: 'Markdown预览', icon: 'article', component: MarkdownTool }
  ]}
]

// 应用状态
const state = reactive({
  currentCategory: null,
  currentTool: null,
  favorites: [],
  recentTools: [],
  darkMode: false
})

// 加载收藏和最近使用
onMounted(async () => {
  try {
    state.favorites = await GetFavorites() || []
    state.recentTools = await GetRecent() || []
  } catch (error) {
    console.error('加载用户数据失败:', error)
    state.favorites = []
    state.recentTools = []
  }
})

// 工具选择函数
async function selectTool(categoryId, toolId) {
  state.currentCategory = categoryId
  state.currentTool = toolId
  
  // 记录最近使用
  await AddRecent(toolId)
  state.recentTools = await GetRecent() || []
}

// 收藏工具
async function toggleFavorite(toolId) {
  const isFavorite = state.favorites.includes(toolId)
  
  try {
    if (isFavorite) {
      await RemoveFavorite(toolId)
    } else {
      await AddFavorite(toolId)
    }
    
    state.favorites = await GetFavorites() || []
  } catch (error) {
    console.error('收藏操作失败:', error)
  }
}

// 切换暗黑模式
function toggleDarkMode() {
  state.darkMode = !state.darkMode
  document.body.classList.toggle('dark-mode', state.darkMode)
}

// 查找工具信息
function findTool(toolId) {
  for (const category of categories) {
    for (const tool of category.tools) {
      if (tool.id === toolId) {
        return { ...tool, categoryId: category.id }
      }
    }
  }
  return null
}

// 获取当前工具组件
function getCurrentToolComponent() {
  if (!state.currentTool) return null
  
  const tool = findTool(state.currentTool)
  return tool ? tool.component : null
}
</script>

<template>
  <div class="app-container" :class="{ 'dark-mode': state.darkMode }">
    <!-- 侧边栏 -->
    <div class="sidebar">
      <div class="logo">
        <h1>GoCrack</h1>
        <button class="theme-toggle" @click="toggleDarkMode">
          <span class="material-icons">{{ state.darkMode ? 'light_mode' : 'dark_mode' }}</span>
        </button>
      </div>
      
      <!-- 最近使用 -->
      <div class="section" v-if="state.recentTools.length > 0">
        <h2>最近使用</h2>
        <ul class="tool-list">
          <li v-for="toolId in state.recentTools" :key="toolId" 
              @click="selectTool(findTool(toolId)?.categoryId, toolId)"
              :class="{ active: state.currentTool === toolId }">
            <span class="material-icons">{{ findTool(toolId)?.icon }}</span>
            <span>{{ findTool(toolId)?.name }}</span>
            <button class="favorite-btn" @click.stop="toggleFavorite(toolId)">
              <span class="material-icons">
                {{ state.favorites.includes(toolId) ? 'star' : 'star_border' }}
              </span>
            </button>
          </li>
        </ul>
      </div>
      
      <!-- 收藏 -->
      <div class="section" v-if="state.favorites.length > 0">
        <h2>收藏</h2>
        <ul class="tool-list">
          <li v-for="toolId in state.favorites" :key="toolId" 
              @click="selectTool(findTool(toolId)?.categoryId, toolId)"
              :class="{ active: state.currentTool === toolId }">
            <span class="material-icons">{{ findTool(toolId)?.icon }}</span>
            <span>{{ findTool(toolId)?.name }}</span>
            <button class="favorite-btn" @click.stop="toggleFavorite(toolId)">
              <span class="material-icons">star</span>
            </button>
          </li>
        </ul>
      </div>
      
      <!-- 工具分类 -->
      <div v-for="category in categories" :key="category.id" class="section">
        <h2>{{ category.name }}</h2>
        <ul class="tool-list">
          <li v-for="tool in category.tools" :key="tool.id" 
              @click="selectTool(category.id, tool.id)"
              :class="{ active: state.currentTool === tool.id }">
            <span class="material-icons">{{ tool.icon }}</span>
            <span>{{ tool.name }}</span>
            <button class="favorite-btn" @click.stop="toggleFavorite(tool.id)">
              <span class="material-icons">
                {{ state.favorites.includes(tool.id) ? 'star' : 'star_border' }}
              </span>
            </button>
          </li>
        </ul>
      </div>
    </div>
    
    <!-- 主内容区 -->
    <div class="main-content">
      <component 
        v-if="getCurrentToolComponent()" 
        :is="getCurrentToolComponent()" 
      />
      <div v-else class="welcome-screen">
        <h1>欢迎使用 GoCrack</h1>
        <p>请从左侧选择一个工具开始使用</p>
        <div class="tool-categories">
          <div v-for="category in categories" :key="category.id" class="category-card">
            <h2>{{ category.name }}</h2>
            <div class="category-tools">
              <div v-for="tool in category.tools" :key="tool.id" 
                   class="tool-card" @click="selectTool(category.id, tool.id)">
                <span class="material-icons">{{ tool.icon }}</span>
                <span>{{ tool.name }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.app-container {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

.sidebar {
  width: 250px;
  background-color: var(--sidebar-bg);
  border-right: 1px solid var(--border-color);
  overflow-y: auto;
  padding: 16px;
}

.logo {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24px;
}

.logo h1 {
  margin: 0;
  font-size: 24px;
  color: var(--primary-color);
}

.theme-toggle {
  background: none;
  border: none;
  color: var(--text-color);
  padding: 4px;
  border-radius: 50%;
}

.theme-toggle:hover {
  background-color: var(--hover-color);
}

.section {
  margin-bottom: 24px;
}

.section h2 {
  font-size: 16px;
  margin-bottom: 8px;
  color: var(--secondary-color);
}

.tool-list {
  list-style: none;
}

.tool-list li {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  border-radius: 4px;
  cursor: pointer;
  margin-bottom: 4px;
  transition: background-color 0.2s;
}

.tool-list li:hover {
  background-color: var(--hover-color);
}

.tool-list li.active {
  background-color: var(--active-color);
  font-weight: bold;
}

.tool-list li .material-icons {
  margin-right: 8px;
  font-size: 18px;
}

.favorite-btn {
  background: none;
  border: none;
  color: var(--text-color);
  padding: 4px;
  margin-left: auto;
}

.favorite-btn:hover {
  background-color: var(--hover-color);
}

.favorite-btn .material-icons {
  font-size: 18px;
  color: gold;
}

.main-content {
  flex: 1;
  padding: 24px;
  overflow-y: auto;
}

.welcome-screen {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  text-align: center;
  padding: 20px;
}

.welcome-screen h1 {
  font-size: 32px;
  margin-bottom: 16px;
}

.welcome-screen p {
  font-size: 18px;
  color: var(--secondary-color);
  margin-bottom: 30px;
}

.tool-categories {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 20px;
  width: 100%;
}

.category-card {
  background-color: var(--card-bg);
  border-radius: 8px;
  padding: 16px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  width: 100%;
  max-width: 400px;
}

.category-card h2 {
  font-size: 18px;
  margin-bottom: 12px;
  color: var(--primary-color);
}

.category-tools {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.tool-card {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  background-color: var(--background-color);
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.tool-card:hover {
  background-color: var(--hover-color);
}

.tool-card .material-icons {
  margin-right: 8px;
  font-size: 18px;
}
</style>