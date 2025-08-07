#!/bin/bash

# 检测系统并安装所需依赖
echo "正在检测系统并安装所需依赖..."

# 检测操作系统类型
if [[ "$OSTYPE" == "linux-gnu"* ]]; then
    echo "检测到Linux系统，正在安装Linux依赖..."
    chmod +x cmd/build/linux_deps_install.sh
    ./cmd/build/linux_deps_install.sh
elif [[ "$OSTYPE" == "darwin"* ]]; then
    echo "检测到macOS系统，正在修复环境..."
    chmod +x cmd/build/macos_fix.sh
    ./cmd/build/macos_fix.sh
elif [[ "$OSTYPE" == "msys" || "$OSTYPE" == "win32" ]]; then
    echo "检测到Windows系统，请运行 cmd/build/windows_fix.bat 脚本..."
    # 在Windows下无法直接执行bat文件，提示用户手动执行
    echo "请手动双击运行 cmd/build/windows_fix.bat 文件"
else
    echo "未知的操作系统类型: $OSTYPE"
    echo "请根据您的系统手动安装依赖"
fi

echo "依赖检查完成！"