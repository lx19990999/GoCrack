<script setup>
import { ref, onMounted } from 'vue'
import GoCrackApp from './components/GoCrackApp.vue'
</script>

<template>
  <GoCrackApp />
</template>

<style>
@import url('https://fonts.googleapis.com/icon?family=Material+Icons');

:root {
  --primary-color: #4a86e8;
  --secondary-color: #6c757d;
  --background-color: #f8f9fa;
  --sidebar-bg: #f0f0f0;
  --card-bg: #ffffff;
  --text-color: #333333;
  --border-color: #dee2e6;
  --hover-color: #e9ecef;
  --active-color: #e2e6ea;
}

.dark-mode {
  --primary-color: #4a86e8;
  --secondary-color: #adb5bd;
  --background-color: #121212;
  --sidebar-bg: #1e1e1e;
  --card-bg: #2d2d2d;
  --text-color: #f8f9fa;
  --border-color: #495057;
  --hover-color: #343a40;
  --active-color: #3a3f44;
}

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, 'Open Sans', 'Helvetica Neue', sans-serif;
  background-color: var(--background-color);
  color: var(--text-color);
  transition: background-color 0.3s, color 0.3s;
}

button {
  cursor: pointer;
  background-color: var(--primary-color);
  color: white;
  border: none;
  border-radius: 4px;
  padding: 8px 16px;
  font-size: 14px;
  transition: background-color 0.2s;
}

button:hover {
  background-color: #3a75d7;
}

input, select, textarea {
  background-color: var(--card-bg);
  color: var(--text-color);
  border: 1px solid var(--border-color);
  border-radius: 4px;
  padding: 8px;
  font-size: 14px;
}

textarea {
  width: 100%;
  min-height: 150px;
  resize: vertical;
}

h1, h2, h3, h4 {
  margin-bottom: 16px;
  color: var(--text-color);
}

pre {
  background-color: var(--card-bg);
  padding: 12px;
  border-radius: 4px;
  overflow-x: auto;
  font-family: 'Courier New', Courier, monospace;
  border: 1px solid var(--border-color);
}
</style>