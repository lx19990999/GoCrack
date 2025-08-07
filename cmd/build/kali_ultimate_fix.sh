#!/bin/bash

echo "正在执行Kali Linux终极修复脚本..."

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

# 查找WebKit2GTK文件
echo "正在查找WebKit2GTK文件..."
WEBKIT_PC=$(find /usr -name "webkit2gtk-4.1.pc" 2>/dev/null)

if [ -z "$WEBKIT_PC" ]; then
    echo "未找到WebKit2GTK 4.1.pc文件，尝试查找其他版本..."
    WEBKIT_PC=$(find /usr -name "webkit2gtk*.pc" 2>/dev/null | head -n 1)
    
    if [ -z "$WEBKIT_PC" ]; then
        echo "错误：未找到任何版本的WebKit2GTK。"
        exit 1
    fi
fi

echo "找到WebKit2GTK文件：$WEBKIT_PC"
WEBKIT_VERSION=$(basename "$WEBKIT_PC" | sed 's/webkit2gtk-\(.*\)\.pc/\1/')
echo "WebKit2GTK版本：$WEBKIT_VERSION"
WEBKIT_DIR=$(dirname "$WEBKIT_PC")

# 方法1：创建符号链接
echo "方法1：创建符号链接..."
ln -sf "$WEBKIT_PC" "$WEBKIT_DIR/webkit2gtk-4.0.pc"
echo "符号链接创建成功！"

# 方法2：设置PKG_CONFIG_PATH环境变量
echo "方法2：设置PKG_CONFIG_PATH环境变量..."
echo "export PKG_CONFIG_PATH=$WEBKIT_DIR" >> ~/.bashrc
echo "export PKG_CONFIG_PATH=$WEBKIT_DIR" >> ~/.profile
export PKG_CONFIG_PATH="$WEBKIT_DIR"
echo "环境变量设置成功！"

# 方法3：修改Wails源代码
echo "方法3：尝试修改Wails源代码..."
WAILS_DIR=$(go env GOPATH)/pkg/mod/github.com/wailsapp/wails/v2@*
WEBVIEW_FILE=$(find $WAILS_DIR -name "webview_linux.go" 2>/dev/null | head -n 1)

if [ -n "$WEBVIEW_FILE" ]; then
    echo "找到Wails的WebView源代码文件：$WEBVIEW_FILE"
    
    # 检查文件权限
    if [ -w "$WEBVIEW_FILE" ]; then
        # 备份原始文件
        cp "$WEBVIEW_FILE" "${WEBVIEW_FILE}.bak"
        echo "已备份原始文件到：${WEBVIEW_FILE}.bak"
        
        # 修改源代码
        sed -i "s/webkit2gtk-4.0/webkit2gtk-$WEBKIT_VERSION/g" "$WEBVIEW_FILE" && echo "源代码修改成功！"
    else
        echo "警告：没有文件写入权限，跳过源代码修改。"
    fi
else
    echo "未找到Wails的WebView源代码文件，跳过源代码修改。"
fi

# 方法4：创建自定义构建脚本
echo "方法4：创建自定义构建脚本..."
cat > ~/wails-build.sh << EOF
#!/bin/bash
export PKG_CONFIG_PATH="$WEBKIT_DIR"
wails build -tags webkit2_gtk$WEBKIT_VERSION
EOF
chmod +x ~/wails-build.sh
echo "自定义构建脚本创建成功：~/wails-build.sh"

echo "修复完成！请尝试以下命令构建项目："
echo "1. 直接构建：wails build"
echo "2. 使用自定义构建脚本：~/wails-build.sh"
echo "3. 使用标签构建：wails build -tags webkit2_gtk$WEBKIT_VERSION"