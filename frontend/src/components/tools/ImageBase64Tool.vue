<script setup>
import { reactive, ref } from 'vue'

const state = reactive({
  imagePreview: null,
  base64Output: '',
  imageType: 'image/png',
  maxWidth: 800,
  maxHeight: 600,
  quality: 0.8,
  error: ''
})

const fileInput = ref(null)

function handleFileSelect(event) {
  const file = event.target.files[0]
  if (!file) return
  
  state.error = ''
  
  // 检查文件类型
  if (!file.type.startsWith('image/')) {
    state.error = '请选择图片文件'
    return
  }
  
  state.imageType = file.type
  
  const reader = new FileReader()
  reader.onload = (e) => {
    state.imagePreview = e.target.result
    processImage(e.target.result)
  }
  reader.readAsDataURL(file)
}

function processImage(dataUrl) {
  const img = new Image()
  img.onload = () => {
    // 调整图片大小
    const canvas = document.createElement('canvas')
    let width = img.width
    let height = img.height
    
    // 如果图片尺寸超过最大限制，按比例缩小
    if (width > state.maxWidth || height > state.maxHeight) {
      const ratio = Math.min(state.maxWidth / width, state.maxHeight / height)
      width *= ratio
      height *= ratio
    }
    
    canvas.width = width
    canvas.height = height
    const ctx = canvas.getContext('2d')
    ctx.drawImage(img, 0, 0, width, height)
    
    // 转换为Base64
    state.base64Output = canvas.toDataURL(state.imageType, state.quality)
  }
  img.src = dataUrl
}

function copyToClipboard() {
  navigator.clipboard.writeText(state.base64Output)
}

function clearImage() {
  state.imagePreview = null
  state.base64Output = ''
  state.error = ''
  if (fileInput.value) {
    fileInput.value.value = ''
  }
}
</script>

<template>
  <div class="tool-container">
    <h2>图片转Base64</h2>
    
    <div class="tool-description">
      <p>将图片文件转换为Base64编码，可用于在CSS、HTML或其他地方内联图片。</p>
    </div>
    
    <div class="tool-controls">
      <div class="settings">
        <div class="setting-group">
          <label>最大宽度:</label>
          <input type="number" v-model="state.maxWidth" min="1" max="5000" />
        </div>
        <div class="setting-group">
          <label>最大高度:</label>
          <input type="number" v-model="state.maxHeight" min="1" max="5000" />
        </div>
        <div class="setting-group">
          <label>质量 (0-1):</label>
          <input type="number" v-model="state.quality" min="0.1" max="1" step="0.1" />
        </div>
      </div>
      
      <div class="file-input">
        <input 
          type="file" 
          ref="fileInput"
          accept="image/*" 
          @change="handleFileSelect" 
        />
        <button @click="clearImage" v-if="state.imagePreview">清除</button>
      </div>
    </div>
    
    <div class="error-message" v-if="state.error">{{ state.error }}</div>
    
    <div class="image-preview" v-if="state.imagePreview">
      <h3>图片预览</h3>
      <img :src="state.imagePreview" alt="预览" />
    </div>
    
    <div class="output-container" v-if="state.base64Output">
      <h3>Base64 输出</h3>
      <textarea v-model="state.base64Output" readonly></textarea>
      <button @click="copyToClipboard">复制</button>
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

.tool-description {
  margin-bottom: 16px;
  color: var(--secondary-color);
}

.tool-controls {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin-bottom: 16px;
}

.settings {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}

.setting-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.file-input {
  display: flex;
  align-items: center;
  gap: 16px;
}

.error-message {
  color: var(--error-color);
  margin-bottom: 16px;
}

.image-preview {
  margin-bottom: 16px;
}

.image-preview img {
  max-width: 100%;
  max-height: 300px;
  border: 1px solid var(--border-color);
  border-radius: 4px;
}

.output-container {
  display: flex;
  flex-direction: column;
}

textarea {
  min-height: 150px;
  margin-bottom: 8px;
  font-family: monospace;
}

button {
  align-self: flex-end;
}
</style>