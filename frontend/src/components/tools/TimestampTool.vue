<script setup>
import { reactive, onMounted } from 'vue'
import { ConvertTimestamp, GetCurrentTimestamp } from '../../../wailsjs/go/main/App'

const state = reactive({
  input: '',
  output: '',
  format: 'RFC3339',
  current: {
    timestamp: 0,
    formatted: ''
  }
})

// 页面加载时获取当前时间戳
onMounted(async () => {
  await getCurrentTimestamp()
})

async function convertTimestamp() {
  try {
    state.output = await ConvertTimestamp(parseInt(state.input), state.format)
  } catch (error) {
    state.output = '错误: ' + error
  }
}

async function getCurrentTimestamp() {
  try {
    state.current = await GetCurrentTimestamp()
    state.input = state.current.timestamp.toString()
    state.output = state.current.formatted
  } catch (error) {
    console.error('获取当前时间戳失败:', error)
  }
}

function copyToClipboard(text) {
  navigator.clipboard.writeText(text)
}
</script>

<template>
  <div class="tool-container">
    <h2>时间戳转换器</h2>
    <div class="tool-controls">
      <div class="input-group">
        <label>格式:</label>
        <select v-model="state.format">
          <option value="RFC3339">RFC3339</option>
          <option value="2006-01-02 15:04:05">YYYY-MM-DD HH:MM:SS</option>
          <option value="01/02/2006">MM/DD/YYYY</option>
          <option value="02/01/2006">DD/MM/YYYY</option>
          <option value="2006/01/02">YYYY/MM/DD</option>
          <option value="15:04:05">HH:MM:SS</option>
        </select>
      </div>
      <button @click="convertTimestamp">转换</button>
      <button @click="getCurrentTimestamp">获取当前时间</button>
    </div>
    <div class="timestamp-container">
      <div class="input-container">
        <h3>Unix 时间戳</h3>
        <input type="text" v-model="state.input" placeholder="输入Unix时间戳">
      </div>
      <div class="output-container">
        <h3>格式化时间</h3>
        <div class="output-value">
          <span>{{ state.output }}</span>
          <button v-if="state.output" @click="copyToClipboard(state.output)">复制</button>
        </div>
      </div>
    </div>
    <div class="current-time">
      <h3>当前时间</h3>
      <div class="time-info">
        <div class="time-item">
          <span class="label">Unix 时间戳:</span>
          <span class="value">{{ state.current.timestamp }}</span>
          <button @click="copyToClipboard(state.current.timestamp.toString())">复制</button>
        </div>
        <div class="time-item">
          <span class="label">格式化时间:</span>
          <span class="value">{{ state.current.formatted }}</span>
          <button @click="copyToClipboard(state.current.formatted)">复制</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tool-container {
  background-color: var(--card-bg);
  border-radius: 8px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.tool-controls {
  display: flex;
  align-items: center;
  margin-bottom: 16px;
  gap: 16px;
  flex-wrap: wrap;
}

.input-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.timestamp-container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  margin-bottom: 24px;
}

.input-container, .output-container {
  display: flex;
  flex-direction: column;
}

input {
  padding: 8px;
  font-family: monospace;
}

.output-value {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px;
  background-color: var(--background-color);
  border-radius: 4px;
  font-family: monospace;
}

.current-time {
  background-color: var(--background-color);
  border-radius: 4px;
  padding: 16px;
}

.time-info {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.time-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.label {
  font-weight: bold;
  min-width: 100px;
}

.value {
  font-family: monospace;
  flex-grow: 1;
}
</style>