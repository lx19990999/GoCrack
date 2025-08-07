#!/bin/bash

echo "正在执行Kali Linux Wails补丁脚本..."

# 检查是否有sudo权限
if [ "$(id -u)" -ne 0 ]; then
    echo "此脚本需要sudo权限来修改系统文件。"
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
WEBKIT_VERSION=$(basename "$WEBKIT_PC" | sed 's/webkit2gtk-\(.*\)\.pc/\1/')
echo "WebKit2GTK版本：$WEBKIT_VERSION"

# 查找Wails的WebView源代码文件
echo "正在查找Wails的WebView源代码文件..."
WAILS_DIR=$(go env GOPATH)/pkg/mod/github.com/wailsapp/wails/v2@*
WEBVIEW_FILE=$(find $WAILS_DIR -name "webview_linux.go" 2>/dev/null | head -n 1)

if [ -z "$WEBVIEW_FILE" ]; then
    echo "错误：未找到Wails的WebView源代码文件。"
    echo "尝试在其他位置查找..."
    WEBVIEW_FILE=$(find $(go env GOPATH) -name "webview_linux.go" 2>/dev/null | grep -i wails | head -n 1)
    
    if [ -z "$WEBVIEW_FILE" ]; then
        echo "错误：无法找到Wails的WebView源代码文件。"
        
        # 创建符号链接作为备选方案
        echo "尝试创建符号链接作为备选方案..."
        WEBKIT_DIR=$(dirname "$WEBKIT_PC")
        ln -sf "$WEBKIT_PC" "$WEBKIT_DIR/webkit2gtk-4.0.pc"
        echo "符号链接创建成功！"
        
        # 设置PKG_CONFIG_PATH环境变量
        echo "正在设置PKG_CONFIG_PATH环境变量..."
        echo "export PKG_CONFIG_PATH=$WEBKIT_DIR" >> ~/.bashrc
        echo "export PKG_CONFIG_PATH=$WEBKIT_DIR" >> ~/.profile
        export PKG_CONFIG_PATH="$WEBKIT_DIR"
        echo "环境变量设置成功！"
        
        echo "请尝试运行 'wails build' 命令。"
        exit 0
    fi
fi

echo "找到Wails的WebView源代码文件：$WEBVIEW_FILE"

# 检查文件权限
if [ ! -w "$WEBVIEW_FILE" ]; then
    echo "警告：没有文件写入权限，尝试更改权限..."
    chmod +w "$WEBVIEW_FILE" || {
        echo "错误：无法更改文件权限。"
        echo "尝试创建符号链接作为备选方案..."
        WEBKIT_DIR=$(dirname "$WEBKIT_PC")
        ln -sf "$WEBKIT_PC" "$WEBKIT_DIR/webkit2gtk-4.0.pc"
        echo "符号链接创建成功！"
        
        # 设置PKG_CONFIG_PATH环境变量
        echo "正在设置PKG_CONFIG_PATH环境变量..."
        echo "export PKG_CONFIG_PATH=$WEBKIT_DIR" >> ~/.bashrc
        echo "export PKG_CONFIG_PATH=$WEBKIT_DIR" >> ~/.profile
        export PKG_CONFIG_PATH="$WEBKIT_DIR"
        echo "环境变量设置成功！"
        
        echo "请尝试运行 'wails build' 命令。"
        exit 0
    }
fi

# 备份原始文件
echo "正在备份原始文件..."
cp "$WEBVIEW_FILE" "${WEBVIEW_FILE}.bak" || {
    echo "警告：无法创建备份文件。继续修改源代码..."
}

# 修改源代码，将webkit2gtk-4.0替换为检测到的WebKit2GTK版本
echo "正在修改源代码，将webkit2gtk-4.0替换为webkit2gtk-$WEBKIT_VERSION..."
sed -i "s/webkit2gtk-4.0/webkit2gtk-$WEBKIT_VERSION/g" "$WEBVIEW_FILE" || {
    echo "错误：无法修改源代码。"
    echo "尝试创建符号链接作为备选方案..."
    WEBKIT_DIR=$(dirname "$WEBKIT_PC")
    ln -sf "$WEBKIT_PC" "$WEBKIT_DIR/webkit2gtk-4.0.pc"
    echo "符号链接创建成功！"
    
    # 设置PKG_CONFIG_PATH环境变量
    echo "正在设置PKG_CONFIG_PATH环境变量..."
    echo "export PKG_CONFIG_PATH=$WEBKIT_DIR" >> ~/.bashrc
    echo "export PKG_CONFIG_PATH=$WEBKIT_DIR" >> ~/.profile
    export PKG_CONFIG_PATH="$WEBKIT_DIR"
    echo "环境变量设置成功！"
    
    echo "请尝试运行 'wails build' 命令。"
    exit 0
}

echo "修改完成！现在可以尝试运行 'wails build' 命令了。"