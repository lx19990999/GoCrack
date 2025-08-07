#!/bin/bash

# 通用Linux构建脚本
echo "正在执行Linux通用构建脚本..."

# 检测Linux发行版
if [ -f /etc/os-release ]; then
    . /etc/os-release
    OS=$NAME
    VER=$VERSION_ID
else
    echo "无法检测Linux发行版，将尝试通用方法构建。"
    OS="Unknown"
fi

echo "检测到的Linux发行版: $OS $VER"

# 根据不同的发行版选择构建方法
case "$OS" in
    "Kali GNU/Linux")
        echo "检测到Kali Linux，使用特定的构建方法..."
        
        # 检查是否安装了WebKit2GTK 4.1
        if [ ! -f /usr/lib/pkgconfig/webkit2gtk-4.1.pc ]; then
            echo "未检测到WebKit2GTK 4.1，正在安装..."
            sudo apt update
            sudo apt install -y libgtk-3-dev libwebkit2gtk-4.1-dev
        fi
        
        # 使用WebKit2GTK 4.1构建
        echo "正在使用WebKit2GTK 4.1构建GoCrack..."
        export PKG_CONFIG_PATH=/usr/lib/pkgconfig
        export WEBKIT_VERSION=4.1
        wails build -tags webkit2_gtk4.1
        ;;
        
    "Ubuntu"|"Debian GNU/Linux"|"Debian")
        echo "检测到Ubuntu/Debian，使用标准构建方法..."
        
        # 检查是否安装了WebKit2GTK 4.0
        if [ ! -f /usr/lib/pkgconfig/webkit2gtk-4.0.pc ]; then
            echo "未检测到WebKit2GTK 4.0，正在安装..."
            sudo apt update
            sudo apt install -y libgtk-3-dev libwebkit2gtk-4.0-dev
        fi
        
        # 标准构建
        wails build
        ;;
        
    "Fedora")
        echo "检测到Fedora，使用标准构建方法..."
        
        # 检查是否安装了WebKit2GTK
        if ! pkg-config --exists webkit2gtk-4.0; then
            echo "未检测到WebKit2GTK，正在安装..."
            sudo dnf install -y gtk3-devel webkit2gtk3-devel
        fi
        
        # 标准构建
        wails build
        ;;
        
    "Arch Linux")
        echo "检测到Arch Linux，使用标准构建方法..."
        
        # 检查是否安装了WebKit2GTK
        if ! pkg-config --exists webkit2gtk-4.0; then
            echo "未检测到WebKit2GTK，正在安装..."
            sudo pacman -S gtk3 webkit2gtk
        fi
        
        # 标准构建
        wails build
        ;;
        
    *)
        echo "未知的Linux发行版，尝试通用方法构建..."
        
        # 尝试检测WebKit2GTK版本
        if pkg-config --exists webkit2gtk-4.0; then
            echo "检测到WebKit2GTK 4.0，使用标准构建方法..."
            wails build
        elif pkg-config --exists webkit2gtk-4.1; then
            echo "检测到WebKit2GTK 4.1，使用特定的构建方法..."
            export PKG_CONFIG_PATH=/usr/lib/pkgconfig
            export WEBKIT_VERSION=4.1
            wails build -tags webkit2_gtk4.1
        else
            echo "未检测到WebKit2GTK，请手动安装相应的依赖后再尝试构建。"
            exit 1
        fi
        ;;
esac

echo "构建完成！请检查build/bin目录下的可执行文件。"