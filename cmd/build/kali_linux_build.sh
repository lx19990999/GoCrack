#!/bin/bash

# 针对Kali Linux的特别构建脚本
echo "正在执行Kali Linux特别构建..."

# 检查是否安装了WebKit2GTK 4.1
if [ ! -f /usr/lib/pkgconfig/webkit2gtk-4.1.pc ]; then
    echo "未检测到WebKit2GTK 4.1，正在安装..."
    sudo apt update
    sudo apt install -y libgtk-3-dev libwebkit2gtk-4.1-dev
fi

# 设置环境变量，使用WebKit2GTK 4.1
export PKG_CONFIG_PATH=/usr/lib/pkgconfig
export WEBKIT_VERSION=4.1

# 使用特定标签构建
echo "正在使用WebKit2GTK 4.1构建GoCrack..."
wails build -tags webkit2_gtk4.1

echo "构建完成！请检查build/bin目录下的可执行文件。"