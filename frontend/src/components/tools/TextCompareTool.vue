<script setup>
import { reactive } from 'vue'
import { CompareTexts } from '../../../wailsjs/go/main/App'

const state = reactive({
  text1: '',
  text2: '',
  differences: []
})

async function compareTexts() {
  try {
    state.differences = await CompareTexts(state.text1, state.text2)
  } catch (error) {
    console.error('文本比较错误:', error)
    state.differences = []
  }
}
</script>

<template>
  <div class="tool-container">
    <h2>文本比较</h2>
    <div class="compare-controls">
      <button @click="compareTexts">比较</button>
    </div>
    <div class="text-inputs">
      <div class="text-input">
        <h3>文本 1</h3>
        <textarea v-model="state.text1" placeholder="输入第一段文本"></textarea>
      </div>
      <div class="text-input">
        <h3>文本 2</h3>
        <textarea v-model="state.text2" placeholder="输入第二段文本"></textarea>
      </div>
    </div>
    
    <div class="differences-container" v-if="state.differences.length > 0">
      <h3>差异 ({{ state.differences.length }})</h3>
      <ul class="differences-list">
        <li v-for="(diff, index) in state.differences" :key="index" :class="diff.type">
          <span class="diff-index">{{ index + 1 }}</span>
          <div class="diff-content">
            <div class="diff-line">
              <span class="line-number">行 {{ diff.lineNumber }}</span>
              <span class="diff-type">{{ diff.type === 'added' ? '添加' : diff.type === 'removed' ? '删除' : '修改' }}</span>
            </div>
            <pre>{{ diff.content }}</pre>
          </div>
        </li>
      </ul>
    </div>
    <div class="no-differences" v-else-if="state.text1 && state.text2">
      <p>两段文本完全相同</p>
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

.compare-controls {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 16px;
}

.text-inputs {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  margin-bottom: 24px;
}

.text-input {
  display: flex;
  flex-direction: column;
}

textarea {
  flex: 1;
  min-height: 200px;
  font-family: monospace;
}

.differences-container {
  background-color: var(--background-color);
  border-radius: 4px;
  padding: 16px;
}

.differences-list {
  list-style: none;
  padding: 0;
  margin: 0;
}

.differences-list li {
  display: flex;
  margin-bottom: 16px;
  padding: 8px;
  border-radius: 4px;
}

.differences-list li.added {
  background-color: rgba(40, 167, 69, 0.1);
  border-left: 4px solid #28a745;
}

.differences-list li.removed {
  background-color: rgba(220, 53, 69, 0.1);
  border-left: 4px solid #dc3545;
}

.differences-list li.modified {
  background-color: rgba(255, 193, 7, 0.1);
  border-left: 4px solid #ffc107;
}

.diff-index {
  font-weight: bold;
  margin-right: 12px;
  min-width: 24px;
}

.diff-content {
  flex-grow: 1;
}

.diff-line {
  display: flex;
  justify-content: space-between;
  margin-bottom: 4px;
}

.line-number {
  font-weight: bold;
}

.diff-type {
  font-weight: bold;
}

.diff-type.added {
  color: #28a745;
}

.diff-type.removed {
  color: #dc3545;
}

.diff-type.modified {
  color: #ffc107;
}

pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
}

.no-differences {
  text-align: center;
  padding: 16px;
  background-color: var(--background-color);
  border-radius: 4px;
  color: var(--secondary-color);
}
</style>