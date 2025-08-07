<script setup>
import { reactive } from 'vue'
import { GenerateLoremIpsum } from '../../../wailsjs/go/main/App'

const state = reactive({
  type: 'paragraph',
  count: 1,
  result: ''
})

async function generateLoremIpsum() {
  try {
    state.result = await GenerateLoremIpsum(state.type, state.count)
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
    <h2>Lorem Ipsum 生成器</h2>
    <div class="tool-controls">
      <div class="radio-group">
        <label>
          <input type="radio" v-model="state.type" value="word">
          单词
        </label>
        <label>
          <input type="radio" v-model="state.type" value="sentence">
          句子
        </label>
        <label>
          <input type="radio" v-model="state.type" value="paragraph">
          段落
        </label>
      </div>
      <div class="number-input">
        <label>数量:</label>
        <input type="number" v-model="state.count" min="1" max="100">
      </div>
      <button @click="generateLoremIpsum">生成</button>
    </div>
    <div class="lorem-result" v-if="state.result">
      <h3>生成的文本</h3>
      <div class="lorem-value">
        <textarea v-model="state.result" readonly></textarea>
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

.lorem-result {
  margin-top: 16px;
}

.lorem-value {
  display: flex;
  flex-direction: column;
}

textarea {
  width: 100%;
  min-height: 200px;
  margin-bottom: 8px;
  font-family: 'Times New Roman', Times, serif;
}

button {
  align-self: flex-end;
}
</style>