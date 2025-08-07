<script setup>
import { reactive } from 'vue'
import { Base64Encode, Base64Decode } from '../../../wailsjs/go/main/App'

const state = reactive({
  input: '',
  output: '',
  mode: 'encode'
})

async function process() {
  try {
    if (state.mode === 'encode') {
      state.output = await Base64Encode(state.input)
    } else {
      state.output = await Base64Decode(state.input)
    }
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
    <h2>Base64 编码/解码</h2>
    <div class="tool-controls">
      <div class="radio-group">
        <label>
          <input type="radio" v-model="state.mode" value="encode">
          编码
        </label>
        <label>
          <input type="radio" v-model="state.mode" value="decode">
          解码
        </label>
      </div>
      <button @click="process">{{ state.mode === 'encode' ? '编码' : '解码' }}</button>
    </div>
    <div class="input-output-container">
      <div class="input-container">
        <h3>输入</h3>
        <textarea v-model="state.input" placeholder="输入要处理的文本"></textarea>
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

.radio-group {
  display: flex;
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
}

button {
  align-self: flex-end;
}
</style>