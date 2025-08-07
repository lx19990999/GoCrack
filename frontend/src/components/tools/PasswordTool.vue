<script setup>
import { reactive } from 'vue'
import { GeneratePassword } from '../../../wailsjs/go/main/App'

const state = reactive({
  length: 12,
  uppercase: true,
  lowercase: true,
  numbers: true,
  symbols: true,
  result: ''
})

async function generatePassword() {
  try {
    state.result = await GeneratePassword(
      state.length,
      state.uppercase,
      state.lowercase,
      state.numbers,
      state.symbols
    )
  } catch (error) {
    state.result = '错误: ' + error
  }
}

function copyToClipboard() {
  navigator.clipboard.writeText(state.result)
}
</script>

<template>
  <div class="tool-container">
    <h2>密码生成器</h2>
    <div class="options-container">
      <div class="number-input">
        <label>长度:</label>
        <input type="number" v-model="state.length" min="1" max="100">
      </div>
      <div class="checkbox-group">
        <label>
          <input type="checkbox" v-model="state.uppercase">
          大写字母
        </label>
        <label>
          <input type="checkbox" v-model="state.lowercase">
          小写字母
        </label>
        <label>
          <input type="checkbox" v-model="state.numbers">
          数字
        </label>
        <label>
          <input type="checkbox" v-model="state.symbols">
          特殊字符
        </label>
      </div>
      <button @click="generatePassword">生成密码</button>
    </div>
    <div class="password-result" v-if="state.result">
      <h3>生成的密码</h3>
      <div class="password-value">
        <span>{{ state.result }}</span>
        <button @click="copyToClipboard">复制</button>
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

.options-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-bottom: 24px;
}

.number-input {
  display: flex;
  align-items: center;
  gap: 8px;
}

.number-input input {
  width: 60px;
}

.checkbox-group {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}

.password-result {
  background-color: var(--background-color);
  border-radius: 4px;
  padding: 16px;
}

.password-value {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-family: monospace;
  font-size: 18px;
  padding: 12px;
  background-color: var(--card-bg);
  border-radius: 4px;
  margin-top: 8px;
}
</style>