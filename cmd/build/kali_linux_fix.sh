#!/bin/bash

# 针对Kali Linux的特别修复脚本
echo "正在执行Kali Linux特别修复..."

# 安装GTK3和WebKit2GTK依赖
echo "正在安装GTK3和WebKit2GTK依赖..."
sudo apt update
sudo apt install -y libgtk-3-dev libwebkit2gtk-4.1-dev

# 创建WebKit2GTK 4.0的符号链接，指向WebKit2GTK 4.1
if [ -f /usr/lib/pkgconfig/webkit2gtk-4.1.pc ] && [ ! -f /usr/lib/pkgconfig/webkit2gtk-4.0.pc ]; then
    echo "检测到WebKit2GTK 4.1，正在创建WebKit2GTK 4.0的符号链接..."
    sudo ln -sf /usr/lib/pkgconfig/webkit2gtk-4.1.pc /usr/lib/pkgconfig/webkit2gtk-4.0.pc
    echo "符号链接创建完成！"
fi

# 修复esbuild平台兼容性问题
echo "正在修复esbuild平台兼容性问题..."
rm -rf frontend/node_modules
cd frontend
npm install

echo "Kali Linux修复完成！现在可以尝试运行 'wails dev' 或 'wails build' 命令了。"