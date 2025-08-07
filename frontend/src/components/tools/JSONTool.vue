<script setup>
import { reactive } from 'vue'
import { JSONFormat, JSONMinify } from '../../../wailsjs/go/main/App'

const state = reactive({
  input: '',
  output: '',
  indent: 2
})

async function formatJSON() {
  try {
    state.output = await JSONFormat(state.input, state.indent)
  } catch (error) {
    state.output = '错误: ' + error
  }
}

async function minifyJSON() {
  try {
    state.output = await JSONMinify(state.input)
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
    <h2>JSON 格式化</h2>
    <div class="tool-controls">
      <div class="number-input">
        <label>缩进空格数:</label>
        <input type="number" v-model="state.indent" min="0" max="8">
      </div>
      <button @click="formatJSON">格式化</button>
      <button @click="minifyJSON">压缩</button>
    </div>
    <div class="input-output-container">
      <div class="input-container">
        <h3>输入</h3>
        <textarea v-model="state.input" placeholder="输入JSON文本"></textarea>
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

.number-input {
  display: flex;
  align-items: center;
  gap: 8px;
}

.number-input input {
  width: 60px;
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