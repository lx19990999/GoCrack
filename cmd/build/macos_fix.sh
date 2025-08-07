#!/bin/bash

# 修复macOS环境下的esbuild平台兼容性问题
echo "修复macOS环境下的构建问题..."

# 进入项目目录
cd "$(dirname "$0")/../.."

# 删除旧的node_modules目录
echo "删除旧的node_modules目录..."
rm -rf frontend/node_modules

# 重新安装前端依赖
echo "重新安装前端依赖..."
cd frontend
npm install

echo "修复完成！现在可以尝试运行 'wails dev' 或 'wails build' 命令了。"