<script setup>
import { reactive } from 'vue'
import { SQLFormat } from '../../../wailsjs/go/main/App'

const state = reactive({
  input: '',
  output: ''
})

async function formatSQL() {
  try {
    state.output = await SQLFormat(state.input)
  } catch (error) {
    state.output = '错误: ' + error
  }
}

function copyToClipboard() {
  navigator.clipboard.writeText(state.output)
}
</script>

<template>
  <div class="tool-container">
    <h2>SQL 格式化</h2>
    <div class="tool-controls">
      <button @click="formatSQL">格式化</button>
    </div>
    <div class="input-output-container">
      <div class="input-container">
        <h3>输入</h3>
        <textarea v-model="state.input" placeholder="输入SQL查询"></textarea>
      </div>
      <div class="output-container">
        <h3>输出</h3>
        <textarea v-model="state.output" readonly></textarea>
        <button v-if="state.output" @click="copyToClipboard">复制</button>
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
}

.input-output-container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.input-container, .output-container {
  display: flex;
  flex-direction: column;
}

textarea {
  flex: 1;
  min-height: 200px;
  margin-bottom: 8px;
  font-family: monospace;
}

button {
  align-self: flex-end;
}
</style>