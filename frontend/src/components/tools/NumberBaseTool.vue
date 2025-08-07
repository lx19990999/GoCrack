<script setup>
import { reactive } from 'vue'
import { ConvertNumber } from '../../../wailsjs/go/main/App'

const state = reactive({
  input: '',
  output: '',
  fromBase: 10,
  toBase: 16
})

async function convertNumber() {
  try {
    state.output = await ConvertNumber(state.input, state.fromBase, state.toBase)
  } catch (error) {
    state.output = '错误: ' + error
  }
}

function copyToClipboard() {
  navigator.clipboard.writeText(state.output)
}

const bases = [
  { value: 2, label: '二进制' },
  { value: 8, label: '八进制' },
  { value: 10, label: '十进制' },
  { value: 16, label: '十六进制' },
  { value: 32, label: 'Base32' },
  { value: 36, label: 'Base36' }
]
</script>

<template>
  <div class="tool-container">
    <h2>进制转换</h2>
    <div class="tool-controls">
      <div class="base-selector">
        <label>从:</label>
        <select v-model="state.fromBase">
          <option v-for="base in bases" :key="base.value" :value="base.value">
            {{ base.label }} ({{ base.value }})
          </option>
        </select>
      </div>
      <div class="base-selector">
        <label>到:</label>
        <select v-model="state.toBase">
          <option v-for="base in bases" :key="base.value" :value="base.value">
            {{ base.label }} ({{ base.value }})
          </option>
        </select>
      </div>
      <button @click="convertNumber">转换</button>
    </div>
    <div class="input-output-container">
      <div class="input-container">
        <h3>输入 ({{ state.fromBase }}进制)</h3>
        <textarea v-model="state.input" placeholder="输入要转换的数值"></textarea>
      </div>
      <div class="output-container">
        <h3>输出 ({{ state.toBase }}进制)</h3>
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
  flex-wrap: wrap;
}

.base-selector {
  display: flex;
  align-items: center;
  gap: 8px;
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
  min-height: 150px;
  margin-bottom: 8px;
  font-family: monospace;
}

button {
  align-self: flex-end;
}
</style>