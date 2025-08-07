<script setup>
import { reactive, watch } from 'vue'
import { RGBToHex, HexToRGB } from '../../../wailsjs/go/main/App'

const state = reactive({
  r: 0,
  g: 0,
  b: 0,
  hex: '#000000',
  mode: 'rgb-to-hex'
})

watch(() => [state.r, state.g, state.b], async () => {
  if (state.mode === 'rgb-to-hex') {
    await rgbToHex()
  }
})

watch(() => state.hex, async () => {
  if (state.mode === 'hex-to-rgb') {
    await hexToRGB()
  }
})

async function rgbToHex() {
  try {
    state.hex = await RGBToHex(state.r, state.g, state.b)
  } catch (error) {
    console.error('RGB转HEX错误:', error)
  }
}

async function hexToRGB() {
  try {
    const rgb = await HexToRGB(state.hex)
    state.r = rgb.r
    state.g = rgb.g
    state.b = rgb.b
  } catch (error) {
    console.error('HEX转RGB错误:', error)
  }
}

function setMode(mode) {
  state.mode = mode
  if (mode === 'rgb-to-hex') {
    rgbToHex()
  } else {
    hexToRGB()
  }
}

function copyToClipboard(text) {
  navigator.clipboard.writeText(text)
}
</script>

<template>
  <div class="tool-container">
    <h2>颜色转换器</h2>
    <div class="tool-controls">
      <div class="radio-group">
        <label>
          <input type="radio" v-model="state.mode" @change="setMode('rgb-to-hex')" value="rgb-to-hex">
          RGB → HEX
        </label>
        <label>
          <input type="radio" v-model="state.mode" @change="setMode('hex-to-rgb')" value="hex-to-rgb">
          HEX → RGB
        </label>
      </div>
    </div>
    
    <div class="color-preview" :style="{ backgroundColor: state.hex }"></div>
    
    <div class="color-inputs">
      <div class="rgb-inputs" :class="{ active: state.mode === 'rgb-to-hex' }">
        <h3>RGB 值</h3>
        <div class="rgb-sliders">
          <div class="rgb-slider">
            <label>R:</label>
            <input type="range" v-model="state.r" min="0" max="255">
            <input type="number" v-model="state.r" min="0" max="255">
          </div>
          <div class="rgb-slider">
            <label>G:</label>
            <input type="range" v-model="state.g" min="0" max="255">
            <input type="number" v-model="state.g" min="0" max="255">
          </div>
          <div class="rgb-slider">
            <label>B:</label>
            <input type="range" v-model="state.b" min="0" max="255">
            <input type="number" v-model="state.b" min="0" max="255">
          </div>
        </div>
        <div class="rgb-value">
          <span>rgb({{ state.r }}, {{ state.g }}, {{ state.b }})</span>
          <button @click="copyToClipboard(`rgb(${state.r}, ${state.g}, ${state.b})`)">复制</button>
        </div>
      </div>
      
      <div class="hex-input" :class="{ active: state.mode === 'hex-to-rgb' }">
        <h3>HEX 值</h3>
        <div class="hex-value">
          <input type="text" v-model="state.hex" placeholder="#000000">
          <button @click="copyToClipboard(state.hex)">复制</button>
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

.radio-group {
  display: flex;
  gap: 16px;
}

.color-preview {
  width: 100%;
  height: 100px;
  border-radius: 4px;
  margin-bottom: 16px;
  border: 1px solid var(--border-color);
}

.color-inputs {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.rgb-inputs, .hex-input {
  padding: 16px;
  border-radius: 4px;
  background-color: var(--background-color);
  opacity: 0.7;
  transition: opacity 0.3s;
}

.rgb-inputs.active, .hex-input.active {
  opacity: 1;
}

.rgb-sliders {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 16px;
}

.rgb-slider {
  display: flex;
  align-items: center;
  gap: 8px;
}

.rgb-slider label {
  width: 20px;
}

.rgb-slider input[type="range"] {
  flex-grow: 1;
}

.rgb-slider input[type="number"] {
  width: 60px;
}

.rgb-value, .hex-value {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.hex-value input {
  flex-grow: 1;
  margin-right: 8px;
  font-family: monospace;
}
</style>