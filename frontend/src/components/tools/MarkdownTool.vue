<script setup>
import { reactive } from 'vue'
import { PreviewMarkdown } from '../../../wailsjs/go/main/App'

const state = reactive({
  input: '',
  preview: ''
})

async function previewMarkdown() {
  try {
    state.preview = await PreviewMarkdown(state.input)
  } catch (error) {
    state.preview = '<div class="error">预览生成错误: ' + error + '</div>'
  }
}
</script>

<template>
  <div class="tool-container">
    <h2>Markdown 预览</h2>
    <div class="tool-controls">
      <button @click="previewMarkdown">预览</button>
    </div>
    <div class="markdown-container">
      <div class="markdown-input">
        <h3>Markdown</h3>
        <textarea v-model="state.input" placeholder="输入Markdown文本"></textarea>
      </div>
      <div class="markdown-preview">
        <h3>预览</h3>
        <div class="preview-content" v-html="state.preview"></div>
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
  justify-content: flex-end;
  margin-bottom: 16px;
}

.markdown-container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.markdown-input, .markdown-preview {
  display: flex;
  flex-direction: column;
}

textarea {
  flex: 1;
  min-height: 400px;
  font-family: monospace;
}

.preview-content {
  flex: 1;
  padding: 16px;
  background-color: var(--background-color);
  border-radius: 4px;
  overflow-y: auto;
  min-height: 400px;
}

.error {
  color: #dc3545;
  padding: 16px;
  border-left: 4px solid #dc3545;
  background-color: rgba(220, 53, 69, 0.1);
}

/* Markdown 样式 */
:deep(h1), :deep(h2), :deep(h3), :deep(h4), :deep(h5), :deep(h6) {
  margin-top: 0;
  margin-bottom: 16px;
  font-weight: 600;
  line-height: 1.25;
}

:deep(h1) {
  font-size: 2em;
}

:deep(h2) {
  font-size: 1.5em;
}

:deep(h3) {
  font-size: 1.25em;
}

:deep(p) {
  margin-top: 0;
  margin-bottom: 16px;
}

:deep(a) {
  color: var(--primary-color);
  text-decoration: none;
}

:deep(a:hover) {
  text-decoration: underline;
}

:deep(code) {
  font-family: monospace;
  padding: 0.2em 0.4em;
  background-color: rgba(0, 0, 0, 0.05);
  border-radius: 3px;
}

:deep(pre) {
  background-color: rgba(0, 0, 0, 0.05);
  padding: 16px;
  overflow: auto;
  border-radius: 3px;
}

:deep(pre code) {
  background-color: transparent;
  padding: 0;
}

:deep(blockquote) {
  margin: 0;
  padding-left: 16px;
  border-left: 4px solid var(--border-color);
  color: var(--secondary-color);
}

:deep(table) {
  border-collapse: collapse;
  width: 100%;
  margin-bottom: 16px;
}

:deep(th), :deep(td) {
  padding: 8px;
  border: 1px solid var(--border-color);
}

:deep(th) {
  background-color: rgba(0, 0, 0, 0.05);
}
</style>