#!/bin/bash

# 安装Linux环境下Wails所需的依赖
echo "正在安装Wails在Linux环境下所需的依赖..."

# 检测Linux发行版
if [ -f /etc/os-release ]; then
    . /etc/os-release
    OS=$NAME
    VER=$VERSION_ID
else
    echo "无法检测Linux发行版，请手动安装依赖。"
    exit 1
fi

echo "检测到的Linux发行版: $OS $VER"

# 根据不同的发行版安装依赖
case "$OS" in
    "Ubuntu"|"Debian GNU/Linux"|"Debian")
        echo "正在为Ubuntu/Debian安装依赖..."
        sudo apt update
        sudo apt install -y libgtk-3-dev libwebkit2gtk-4.0-dev
        ;;
    "Kali GNU/Linux")
        echo "正在为Kali Linux安装依赖..."
        sudo apt update
        # 尝试不同版本的WebKit2GTK
        if ! sudo apt install -y libgtk-3-dev libwebkit2gtk-4.0-dev; then
            echo "尝试安装替代版本的WebKit2GTK..."
            if ! sudo apt install -y libgtk-3-dev libwebkit2gtk-4.1-dev; then
                echo "尝试安装通用版本的WebKit2GTK..."
                sudo apt install -y libgtk-3-dev libwebkit2gtk-dev
            fi
        fi
        ;;
    "Fedora")
        echo "正在为Fedora安装依赖..."
        sudo dnf install -y gtk3-devel webkit2gtk3-devel
        ;;
    "Arch Linux")
        echo "正在为Arch Linux安装依赖..."
        sudo pacman -S gtk3 webkit2gtk
        ;;
    "openSUSE")
        echo "正在为openSUSE安装依赖..."
        sudo zypper install -y gtk3-devel webkit2gtk3-devel
        ;;
    *)
        echo "不支持的Linux发行版: $OS"
        echo "请尝试手动安装以下依赖:"
        echo "- GTK3开发库 (通常是 libgtk-3-dev)"
        echo "- WebKit2GTK开发库 (尝试 libwebkit2gtk-4.0-dev, libwebkit2gtk-4.1-dev 或 libwebkit2gtk-dev)"
        echo ""
        echo "对于基于Debian的系统，可以尝试:"
        echo "sudo apt update"
        echo "sudo apt install -y libgtk-3-dev libwebkit2gtk-4.0-dev || sudo apt install -y libgtk-3-dev libwebkit2gtk-4.1-dev || sudo apt install -y libgtk-3-dev libwebkit2gtk-dev"
        exit 1
        ;;
esac

echo "依赖安装完成！"

# 创建WebKit2GTK 4.0的符号链接，指向WebKit2GTK 4.1
if [ -f /usr/lib/pkgconfig/webkit2gtk-4.1.pc ] && [ ! -f /usr/lib/pkgconfig/webkit2gtk-4.0.pc ]; then
    echo "检测到WebKit2GTK 4.1，正在创建WebKit2GTK 4.0的符号链接..."
    sudo ln -sf /usr/lib/pkgconfig/webkit2gtk-4.1.pc /usr/lib/pkgconfig/webkit2gtk-4.0.pc
    echo "符号链接创建完成！"
fi

echo "现在可以尝试运行 'wails dev' 或 'wails build' 命令了。"
