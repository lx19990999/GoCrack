<script setup>
import { reactive } from 'vue'
import { GenerateUUID } from '../../../wailsjs/go/main/App'

const state = reactive({
  version: 4,
  count: 1,
  results: []
})

async function generateUUID() {
  try {
    if (state.count === 1) {
      const uuid = await GenerateUUID(state.version)
      state.results = [uuid]
    } else {
      // 多个UUID生成
      state.results = []
      for (let i = 0; i < state.count; i++) {
        const uuid = await GenerateUUID(state.version)
        state.results.push(uuid)
      }
    }
  } catch (error) {
    state.results = ['错误: ' + error]
  }
}

function copyToClipboard(uuid) {
  navigator.clipboard.writeText(uuid)
}

function copyAllToClipboard() {
  navigator.clipboard.writeText(state.results.join('\n'))
}
</script>

<template>
  <div class="tool-container">
    <h2>UUID 生成器</h2>
    <div class="tool-controls">
      <div class="radio-group">
        <label>
          <input type="radio" v-model="state.version" :value="1">
          版本 1 (基于时间)
        </label>
        <label>
          <input type="radio" v-model="state.version" :value="4">
          版本 4 (随机)
        </label>
      </div>
      <div class="number-input">
        <label>数量:</label>
        <input type="number" v-model="state.count" min="1" max="100">
      </div>
      <button @click="generateUUID">生成</button>
    </div>
    <div class="output-list">
      <div class="output-header">
        <h3>生成的UUID</h3>
        <button v-if="state.results.length > 1" @click="copyAllToClipboard">复制全部</button>
      </div>
      <ul>
        <li v-for="(uuid, index) in state.results" :key="index">
          <span class="uuid-value">{{ uuid }}</span>
          <button @click="copyToClipboard(uuid)">复制</button>
        </li>
      </ul>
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

.radio-group {
  display: flex;
  gap: 16px;
}

.number-input {
  display: flex;
  align-items: center;
  gap: 8px;
}

.number-input input {
  width: 60px;
}

.output-list {
  background-color: var(--background-color);
  border-radius: 4px;
  padding: 16px;
}

.output-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.output-header h3 {
  margin: 0;
}

ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid var(--border-color);
}

li:last-child {
  border-bottom: none;
}

.uuid-value {
  font-family: monospace;
  word-break: break-all;
}
</style>