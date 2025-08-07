<script setup>
import { reactive } from 'vue'
import { RegexTest } from '../../../wailsjs/go/main/App'

const state = reactive({
  pattern: '',
  text: '',
  results: []
})

async function testRegex() {
  try {
    state.results = await RegexTest(state.pattern, state.text)
  } catch (error) {
    state.results = ['错误: ' + error]
  }
}

function copyToClipboard(match) {
  navigator.clipboard.writeText(match)
}
</script>

<template>
  <div class="tool-container">
    <h2>正则表达式测试器</h2>
    <div class="regex-inputs">
      <div class="pattern-input">
        <h3>正则表达式</h3>
        <input type="text" v-model="state.pattern" placeholder="输入正则表达式，例如: \d+">
      </div>
      <div class="text-input">
        <h3>测试文本</h3>
        <textarea v-model="state.text" placeholder="输入要测试的文本"></textarea>
      </div>
      <button @click="testRegex">测试</button>
    </div>
    
    <div class="results-container" v-if="state.results.length > 0">
      <h3>匹配结果 ({{ state.results.length }})</h3>
      <ul class="results-list">
        <li v-for="(match, index) in state.results" :key="index">
          <span class="match-index">#{{ index + 1 }}</span>
          <span class="match-value">{{ match }}</span>
          <button @click="copyToClipboard(match)">复制</button>
        </li>
      </ul>
    </div>
    <div class="no-results" v-else-if="state.pattern && state.text">
      <p>没有找到匹配项</p>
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

.regex-inputs {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-bottom: 24px;
}

.pattern-input input {
  width: 100%;
  font-family: monospace;
}

textarea {
  width: 100%;
  min-height: 150px;
  font-family: monospace;
}

.results-container {
  background-color: var(--background-color);
  border-radius: 4px;
  padding: 16px;
}

.results-list {
  list-style: none;
  padding: 0;
  margin: 0;
}

.results-list li {
  display: flex;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid var(--border-color);
}

.results-list li:last-child {
  border-bottom: none;
}

.match-index {
  font-weight: bold;
  margin-right: 12px;
  min-width: 40px;
}

.match-value {
  font-family: monospace;
  flex-grow: 1;
  word-break: break-all;
}

.no-results {
  text-align: center;
  padding: 16px;
  background-color: var(--background-color);
  border-radius: 4px;
  color: var(--secondary-color);
}

button {
  align-self: flex-start;
}
</style>