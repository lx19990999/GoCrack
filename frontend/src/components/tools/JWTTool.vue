<script setup>
import { reactive } from 'vue'
import { DecodeJWT } from '../../../wailsjs/go/main/App'

const state = reactive({
  input: '',
  decoded: {
    header: {},
    payload: {},
    signature: ''
  }
})

async function decodeJWT() {
  try {
    state.decoded = await DecodeJWT(state.input)
  } catch (error) {
    state.decoded = { 
      header: {}, 
      payload: {}, 
      signature: '错误: ' + error 
    }
  }
}
</script>

<template>
  <div class="tool-container">
    <h2>JWT 解码</h2>
    <div class="tool-controls">
      <button @click="decodeJWT">解码</button>
    </div>
    <div class="input-output-container">
      <div class="input-container">
        <h3>JWT Token</h3>
        <textarea v-model="state.input" placeholder="输入JWT令牌"></textarea>
      </div>
      <div class="output-container">
        <h3>解码结果</h3>
        <div class="jwt-result">
          <div class="jwt-section">
            <h4>头部 (Header)</h4>
            <pre>{{ JSON.stringify(state.decoded.header, null, 2) }}</pre>
          </div>
          <div class="jwt-section">
            <h4>载荷 (Payload)</h4>
            <pre>{{ JSON.stringify(state.decoded.payload, null, 2) }}</pre>
          </div>
          <div class="jwt-section">
            <h4>签名 (Signature)</h4>
            <pre>{{ state.decoded.signature }}</pre>
          </div>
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

.jwt-result {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.jwt-section {
  background-color: var(--background-color);
  border-radius: 4px;
  padding: 12px;
}

.jwt-section h4 {
  margin-top: 0;
  margin-bottom: 8px;
}

pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>