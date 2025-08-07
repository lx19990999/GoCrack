<script setup>
import { reactive } from 'vue'
import { MD5Hash, SHA1Hash, SHA256Hash, SHA512Hash } from '../../../wailsjs/go/main/App'

const state = reactive({
  input: '',
  md5: '',
  sha1: '',
  sha256: '',
  sha512: ''
})

async function generateHash() {
  try {
    state.md5 = await MD5Hash(state.input)
    state.sha1 = await SHA1Hash(state.input)
    state.sha256 = await SHA256Hash(state.input)
    state.sha512 = await SHA512Hash(state.input)
  } catch (error) {
    console.error('哈希生成错误:', error)
  }
}

function copyToClipboard(hash) {
  navigator.clipboard.writeText(hash)
}
</script>

<template>
  <div class="tool-container">
    <h2>哈希生成器</h2>
    <div class="tool-controls">
      <button @click="generateHash">生成哈希</button>
    </div>
    <div class="input-container">
      <h3>输入</h3>
      <textarea v-model="state.input" placeholder="输入要哈希的文本"></textarea>
    </div>
    <div class="hash-results">
      <div class="hash-result">
        <h3>MD5</h3>
        <div class="hash-value">
          <span>{{ state.md5 }}</span>
          <button v-if="state.md5" @click="copyToClipboard(state.md5)">复制</button>
        </div>
      </div>
      <div class="hash-result">
        <h3>SHA-1</h3>
        <div class="hash-value">
          <span>{{ state.sha1 }}</span>
          <button v-if="state.sha1" @click="copyToClipboard(state.sha1)">复制</button>
        </div>
      </div>
      <div class="hash-result">
        <h3>SHA-256</h3>
        <div class="hash-value">
          <span>{{ state.sha256 }}</span>
          <button v-if="state.sha256" @click="copyToClipboard(state.sha256)">复制</button>
        </div>
      </div>
      <div class="hash-result">
        <h3>SHA-512</h3>
        <div class="hash-value">
          <span>{{ state.sha512 }}</span>
          <button v-if="state.sha512" @click="copyToClipboard(state.sha512)">复制</button>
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
}

.input-container {
  margin-bottom: 24px;
}

textarea {
  width: 100%;
  min-height: 120px;
  margin-bottom: 8px;
}

.hash-results {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.hash-result {
  background-color: var(--background-color);
  border-radius: 4px;
  padding: 16px;
}

.hash-result h3 {
  margin-top: 0;
  margin-bottom: 8px;
}

.hash-value {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-family: monospace;
  word-break: break-all;
}
</style>