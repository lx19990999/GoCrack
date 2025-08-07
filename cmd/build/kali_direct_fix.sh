#!/bin/bash

echo "正在执行Kali Linux直接修复脚本..."

# 检查是否有sudo权限
if [ "$(id -u)" -ne 0 ]; then
    echo "此脚本需要sudo权限来创建符号链接。"
    echo "请使用sudo运行此脚本。"
    exit 1
fi

# 安装必要的依赖
echo "正在安装必要的依赖..."
apt update
apt install -y libgtk-3-dev libwebkit2gtk-4.1-dev

# 查找WebKit2GTK 4.1.pc文件
echo "正在查找WebKit2GTK 4.1.pc文件..."
WEBKIT_PC=$(find /usr -name "webkit2gtk-4.1.pc" 2>/dev/null)

if [ -z "$WEBKIT_PC" ]; then
    echo "错误：未找到WebKit2GTK 4.1.pc文件。"
    echo "尝试查找其他版本的WebKit2GTK..."
    
    # 尝试查找任何版本的WebKit2GTK
    WEBKIT_PC=$(find /usr -name "webkit2gtk*.pc" 2>/dev/null | head -n 1)
    
    if [ -z "$WEBKIT_PC" ]; then
        echo "错误：未找到任何版本的WebKit2GTK。"
        exit 1
    fi
fi

echo "找到WebKit2GTK文件：$WEBKIT_PC"

# 创建符号链接
echo "正在创建WebKit2GTK 4.0的符号链接..."
WEBKIT_DIR=$(dirname "$WEBKIT_PC")
ln -sf "$WEBKIT_PC" "$WEBKIT_DIR/webkit2gtk-4.0.pc"
echo "符号链接创建成功！"

# 设置PKG_CONFIG_PATH环境变量
echo "正在设置PKG_CONFIG_PATH环境变量..."
echo "export PKG_CONFIG_PATH=$WEBKIT_DIR" >> ~/.bashrc
echo "export PKG_CONFIG_PATH=$WEBKIT_DIR" >> ~/.profile
export PKG_CONFIG_PATH="$WEBKIT_DIR"
echo "环境变量设置成功！"

# 修复esbuild平台兼容性问题
echo "正在修复esbuild平台兼容性问题..."
rm -rf ../frontend/node_modules
cd ../frontend
npm install

echo "修复完成！现在可以尝试运行 'wails build' 命令了。"