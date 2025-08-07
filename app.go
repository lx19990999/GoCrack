package main

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// 配置结构体
type Config struct {
	Theme            string            `json:"theme"`
	Language         string            `json:"language"`
	RecentTools      []string          `json:"recentTools"`
	FavoriteTools    []string          `json:"favoriteTools"`
	ToolSettings     map[string]any    `json:"toolSettings"`
	WindowSize       WindowSize        `json:"windowSize"`
	CustomShortcuts  map[string]string `json:"customShortcuts"`
}

// 窗口大小结构体
type WindowSize struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// App 应用程序结构体
type App struct {
	ctx context.Context
}

// NewApp 创建一个新的App应用程序
func NewApp() *App {
	return &App{}
}

// startup 在应用程序启动时调用
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// 获取配置文件路径
func (a *App) GetConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	// 根据不同操作系统返回不同的配置路径
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(homeDir, ".config", "GoCrack.json")
	case "darwin":
		return filepath.Join(homeDir, ".config", "GoCrack.json")
	default: // linux and others
		return filepath.Join(homeDir, ".config", "GoCrack.json")
	}
}

// 加载配置
func (a *App) LoadConfig() (Config, error) {
	configPath := a.GetConfigPath()
	
	// 默认配置
	defaultConfig := Config{
		Theme:           "system",
		Language:        "zh-CN",
		RecentTools:     []string{},
		FavoriteTools:   []string{},
		ToolSettings:    make(map[string]any),
		CustomShortcuts: make(map[string]string),
		WindowSize: WindowSize{
			Width:  1024,
			Height: 768,
		},
	}
	
	// 如果配置文件不存在，创建默认配置
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		err = a.SaveConfig(defaultConfig)
		return defaultConfig, err
	}
	
	// 读取配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return defaultConfig, err
	}
	
	// 解析JSON
	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return defaultConfig, err
	}
	
	return config, nil
}

// 保存配置
func (a *App) SaveConfig(config Config) error {
	configPath := a.GetConfigPath()
	
	// 确保配置目录存在
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}
	
	// 将配置转换为JSON
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	
	// 写入文件
	return os.WriteFile(configPath, data, 0644)
}

// 添加收藏
func (a *App) AddFavorite(toolID string) (string, error) {
	config, err := a.LoadConfig()
	if err != nil {
		return "", err
	}

	// 检查是否已经收藏
	for _, id := range config.FavoriteTools {
		if id == toolID {
			return "already_exists", nil
		}
	}

	// 添加到收藏
	config.FavoriteTools = append(config.FavoriteTools, toolID)

	if err := a.SaveConfig(config); err != nil {
		return "", err
	}
	
	return "ok", nil
}

// 移除收藏
func (a *App) RemoveFavorite(toolID string) (string, error) {
	config, err := a.LoadConfig()
	if err != nil {
		return "", err
	}

	// 从收藏中移除
	var newFavorites []string
	for _, id := range config.FavoriteTools {
		if id != toolID {
			newFavorites = append(newFavorites, id)
		}
	}
	config.FavoriteTools = newFavorites

	if err := a.SaveConfig(config); err != nil {
		return "", err
	}
	
	return "ok", nil
}

// 获取收藏列表
func (a *App) GetFavorites() ([]string, error) {
	config, err := a.LoadConfig()
	if err != nil {
		return nil, err
	}
	
	return config.FavoriteTools, nil
}

// 添加最近使用
func (a *App) AddRecent(toolID string) (string, error) {
	config, err := a.LoadConfig()
	if err != nil {
		return "", err
	}

	// 从最近使用中移除（如果已存在）
	var newRecent []string
	for _, id := range config.RecentTools {
		if id != toolID {
			newRecent = append(newRecent, id)
		}
	}

	// 添加到最近使用的开头
	config.RecentTools = append([]string{toolID}, newRecent...)

	// 限制最近使用的数量
	if len(config.RecentTools) > 3 {
		config.RecentTools = config.RecentTools[:3]
	}

	if err := a.SaveConfig(config); err != nil {
		return "", err
	}
	
	return "ok", nil
}

// 获取最近使用列表
func (a *App) GetRecent() ([]string, error) {
	config, err := a.LoadConfig()
	if err != nil {
		return nil, err
	}
	
	return config.RecentTools, nil
}

// Base64编码
func (a *App) Base64Encode(input string) string {
	return base64.StdEncoding.EncodeToString([]byte(input))
}

// Base64解码
func (a *App) Base64Decode(input string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(input)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

// URL编码
func (a *App) URLEncode(input string) string {
	return url.QueryEscape(input)
}

// URL解码
func (a *App) URLDecode(input string) (string, error) {
	return url.QueryUnescape(input)
}

// HTML编码
func (a *App) HTMLEncode(input string) string {
	return html.EscapeString(input)
}

// HTML解码
func (a *App) HTMLDecode(input string) string {
	return html.UnescapeString(input)
}

// JSON格式化
func (a *App) JSONFormat(input string, indent int) (string, error) {
	var parsedJSON interface{}
	if err := json.Unmarshal([]byte(input), &parsedJSON); err != nil {
		return "", err
	}

	indentStr := ""
	for i := 0; i < indent; i++ {
		indentStr += " "
	}

	formattedJSON, err := json.MarshalIndent(parsedJSON, "", indentStr)
	if err != nil {
		return "", err
	}
	
	return string(formattedJSON), nil
}

// JSON压缩
func (a *App) JSONMinify(input string) (string, error) {
	var parsedJSON interface{}
	if err := json.Unmarshal([]byte(input), &parsedJSON); err != nil {
		return "", err
	}

	minifiedJSON, err := json.Marshal(parsedJSON)
	if err != nil {
		return "", err
	}
	
	return string(minifiedJSON), nil
}

// XML格式化
func (a *App) XMLFormat(input string, indent int) string {
	// 简单的XML格式化实现
	formatted := ""
	indentLevel := 0
	var inQuote bool
	var inContent bool
	lastChar := ' '

	indentStr := ""
	for i := 0; i < indent; i++ {
		indentStr += " "
	}

	for _, char := range input {
		switch char {
		case '<':
			if !inQuote {
				if inContent && lastChar != '>' {
					formatted += "\n"
				}
				if lastChar == '>' {
					formatted += "\n"
				}
				for i := 0; i < indentLevel; i++ {
					formatted += indentStr
				}
				inContent = false
				if len(input) > len(formatted) && input[len(formatted)] == '/' {
					indentLevel--
				}
			}
			formatted += string(char)
		case '>':
			formatted += string(char)
			if !inQuote {
				if len(input) > len(formatted) && input[len(formatted)-2] != '/' {
					indentLevel++
				}
				inContent = true
			}
		case '"', '\'':
			formatted += string(char)
			if lastChar != '\\' {
				inQuote = !inQuote
			}
		case '\n', '\r', '\t':
			if !inQuote {
				// 忽略空白字符
			} else {
				formatted += string(char)
			}
		default:
			formatted += string(char)
		}
		lastChar = char
	}

	return formatted
}

// XML压缩
func (a *App) XMLMinify(input string) string {
	// 简单的XML压缩实现
	minified := ""
	inQuote := false
	lastChar := ' '
	inTag := false

	for _, char := range input {
		switch char {
		case ' ', '\n', '\r', '\t':
			if inQuote || (inTag && lastChar != ' ' && lastChar != '<') {
				minified += string(char)
			}
		case '"', '\'':
			minified += string(char)
			if lastChar != '\\' {
				inQuote = !inQuote
			}
		case '<':
			minified += string(char)
			inTag = true
		case '>':
			minified += string(char)
			inTag = false
		default:
			minified += string(char)
		}
		lastChar = char
	}

	return minified
}

// SQL格式化
func (a *App) SQLFormat(input string) string {
	// 简单的SQL格式化实现
	formatted := ""
	keywords := []string{"SELECT", "FROM", "WHERE", "JOIN", "LEFT JOIN", "RIGHT JOIN", "INNER JOIN", "GROUP BY", "ORDER BY", "HAVING", "LIMIT", "INSERT INTO", "VALUES", "UPDATE", "SET", "DELETE FROM", "CREATE TABLE", "ALTER TABLE", "DROP TABLE", "CREATE INDEX", "DROP INDEX"}
	
	// 将SQL转换为大写以便于识别关键字
	upperSQL := strings.ToUpper(input)
	
	// 替换多个空格为单个空格
	upperSQL = strings.Join(strings.Fields(upperSQL), " ")
	
	// 在关键字前添加换行符
	for _, keyword := range keywords {
		upperSQL = strings.Replace(upperSQL, " "+keyword+" ", "\n"+keyword+" ", -1)
	}
	
	// 添加适当的缩进
	lines := strings.Split(upperSQL, "\n")
	indentLevel := 0
	
	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" {
			continue
		}
		
		// 减少缩进级别的关键字
		if strings.HasPrefix(trimmedLine, "FROM") || strings.HasPrefix(trimmedLine, "WHERE") || 
		   strings.HasPrefix(trimmedLine, "GROUP BY") || strings.HasPrefix(trimmedLine, "ORDER BY") ||
		   strings.HasPrefix(trimmedLine, "HAVING") || strings.HasPrefix(trimmedLine, "LIMIT") {
			indentLevel = 1
		}
		
		// 添加缩进
		for i := 0; i < indentLevel; i++ {
			formatted += "    "
		}
		
		formatted += trimmedLine + "\n"
		
		// 增加缩进级别的关键字
		if strings.HasPrefix(trimmedLine, "SELECT") {
			indentLevel = 2
		}
	}
	
	return formatted
}

// UUID生成
func (a *App) GenerateUUID(version int) (string, error) {
	var u uuid.UUID
	var err error

	if version == 1 {
		u, err = uuid.NewUUID()
	} else {
		u, err = uuid.NewRandom()
	}

	if err != nil {
		return "", err
	}
	
	return u.String(), nil
}

// 生成多个UUID
func (a *App) GenerateMultipleUUIDs(version int, count int) ([]string, error) {
	if count <= 0 || count > 1000 {
		return nil, fmt.Errorf("无效的UUID数量")
	}

	uuids := make([]string, 0, count)

	for i := 0; i < count; i++ {
		var u uuid.UUID
		var err error

		if version == 1 {
			u, err = uuid.NewUUID()
		} else {
			u, err = uuid.NewRandom()
		}

		if err != nil {
			return nil, err
		}

		uuids = append(uuids, u.String())
	}
	
	return uuids, nil
}

// 哈希生成 - MD5
func (a *App) MD5Hash(input string) string {
	hash := md5.Sum([]byte(input))
	return hex.EncodeToString(hash[:])
}

// 哈希生成 - SHA1
func (a *App) SHA1Hash(input string) string {
	hash := sha1.Sum([]byte(input))
	return hex.EncodeToString(hash[:])
}

// 哈希生成 - SHA256
func (a *App) SHA256Hash(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}

// 哈希生成 - SHA512
func (a *App) SHA512Hash(input string) string {
	hash := sha512.Sum512([]byte(input))
	return hex.EncodeToString(hash[:])
}

// 正则表达式测试
func (a *App) RegexTest(pattern string, text string) ([]string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}

	return re.FindAllString(text, -1), nil
}

// 文本比较
type Difference struct {
	LineNumber int    `json:"lineNumber"`
	Text1      string `json:"text1"`
	Text2      string `json:"text2"`
}

func (a *App) CompareTexts(text1 string, text2 string) []Difference {
	// 简单的行比较
	lines1 := strings.Split(text1, "\n")
	lines2 := strings.Split(text2, "\n")

	var differences []Difference

	maxLines := len(lines1)
	if len(lines2) > maxLines {
		maxLines = len(lines2)
	}

	for i := 0; i < maxLines; i++ {
		var line1, line2 string
		if i < len(lines1) {
			line1 = lines1[i]
		}
		if i < len(lines2) {
			line2 = lines2[i]
		}

		if line1 != line2 {
			differences = append(differences, Difference{
				LineNumber: i + 1,
				Text1:      line1,
				Text2:      line2,
			})
		}
	}
	
	return differences
}

// 时间戳转换
func (a *App) ConvertTimestamp(timestamp int64, format string) string {
	t := time.Unix(timestamp, 0)
	
	if format == "" {
		return t.Format(time.RFC3339)
	}
	
	return t.Format(format)
}

// 当前时间戳
type TimestampInfo struct {
	Timestamp int64  `json:"timestamp"`
	Formatted string `json:"formatted"`
}

func (a *App) GetCurrentTimestamp() TimestampInfo {
	now := time.Now()
	
	return TimestampInfo{
		Timestamp: now.Unix(),
		Formatted: now.Format(time.RFC3339),
	}
}

// 颜色转换 - RGB到HEX
func (a *App) RGBToHex(r int, g int, b int) (string, error) {
	// 验证RGB值
	if r < 0 || r > 255 || g < 0 || g > 255 || b < 0 || b > 255 {
		return "", fmt.Errorf("RGB值必须在0-255之间")
	}

	return fmt.Sprintf("#%02X%02X%02X", r, g, b), nil
}

// 颜色转换 - HEX到RGB
type RGBColor struct {
	R int `json:"r"`
	G int `json:"g"`
	B int `json:"b"`
}

func (a *App) HexToRGB(hexColor string) (RGBColor, error) {
	// 移除#前缀
	hexColor = strings.TrimPrefix(hexColor, "#")

	// 验证HEX值
	if len(hexColor) != 6 {
		return RGBColor{}, fmt.Errorf("HEX值必须是6位")
	}

	// 解析HEX值
	r, err := strconv.ParseUint(hexColor[0:2], 16, 8)
	if err != nil {
		return RGBColor{}, fmt.Errorf("无效的HEX值")
	}
	g, err := strconv.ParseUint(hexColor[2:4], 16, 8)
	if err != nil {
		return RGBColor{}, fmt.Errorf("无效的HEX值")
	}
	b, err := strconv.ParseUint(hexColor[4:6], 16, 8)
	if err != nil {
		return RGBColor{}, fmt.Errorf("无效的HEX值")
	}
	
	return RGBColor{
		R: int(r),
		G: int(g),
		B: int(b),
	}, nil
}

// JWT解码
type JWTInfo struct {
	Header    map[string]interface{} `json:"header"`
	Payload   map[string]interface{} `json:"payload"`
	Signature string                 `json:"signature"`
}

func (a *App) DecodeJWT(token string) (JWTInfo, error) {
	// 分割JWT令牌
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return JWTInfo{}, fmt.Errorf("无效的JWT令牌格式")
	}

	// 解码头部
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return JWTInfo{}, fmt.Errorf("无法解码JWT头部")
	}

	// 解码载荷
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return JWTInfo{}, fmt.Errorf("无法解码JWT载荷")
	}

	// 解析为JSON
	var header, payload map[string]interface{}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return JWTInfo{}, fmt.Errorf("无法解析JWT头部")
	}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return JWTInfo{}, fmt.Errorf("无法解析JWT载荷")
	}

	return JWTInfo{
		Header:    header,
		Payload:   payload,
		Signature: parts[2],
	}, nil
}

// 密码生成器
func (a *App) GeneratePassword(length int, includeUppercase bool, includeLowercase bool, includeNumbers bool, includeSymbols bool) (string, error) {
	if length <= 0 || length > 100 {
		return "", fmt.Errorf("密码长度必须在1-100之间")
	}

	// 构建字符集
	var charset string
	if includeUppercase {
		charset += "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
	if includeLowercase {
		charset += "abcdefghijklmnopqrstuvwxyz"
	}
	if includeNumbers {
		charset += "0123456789"
	}
	if includeSymbols {
		charset += "!@#$%^&*()-_=+[]{}|;:,.<>?/"
	}

	if charset == "" {
		return "", fmt.Errorf("至少需要选择一种字符类型")
	}

	// 生成随机密码
	rand.Seed(time.Now().UnixNano())
	password := make([]byte, length)
	for i := 0; i < length; i++ {
		password[i] = charset[rand.Intn(len(charset))]
	}

	return string(password), nil
}

// Lorem Ipsum生成器
func (a *App) GenerateLoremIpsum(loremType string, count int) (string, error) {
	if count <= 0 || count > 100 {
		return "", fmt.Errorf("数量必须在1-100之间")
	}

	// Lorem Ipsum文本
	loremText := "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum."
	
	words := strings.Fields(loremText)
	sentences := strings.Split(loremText, ". ")
	
	var result string
	
	switch loremType {
	case "word":
		for i := 0; i < count; i++ {
			if i > 0 {
				result += " "
			}
			result += words[rand.Intn(len(words))]
		}
	case "sentence":
		for i := 0; i < count; i++ {
			if i > 0 {
				result += " "
			}
			result += sentences[rand.Intn(len(sentences))] + "."
		}
	case "paragraph":
		for i := 0; i < count; i++ {
			if i > 0 {
				result += "\n\n"
			}
			result += loremText
		}
	default:
		return "", fmt.Errorf("无效的类型，必须是word、sentence或paragraph")
	}

	return result, nil
}

// Markdown预览
func (a *App) PreviewMarkdown(markdown string) string {
	// 简单的Markdown到HTML转换
	html := markdown
	
	// 标题
	re := regexp.MustCompile(`(?m)^# (.+)$`)
	html = re.ReplaceAllString(html, "<h1>$1</h1>")
	
	re = regexp.MustCompile(`(?m)^## (.+)$`)
	html = re.ReplaceAllString(html, "<h2>$1</h2>")
	
	re = regexp.MustCompile(`(?m)^### (.+)$`)
	html = re.ReplaceAllString(html, "<h3>$1</h3>")
	
	// 粗体
	re = regexp.MustCompile(`\*\*(.+?)\*\*`)
	html = re.ReplaceAllString(html, "<strong>$1</strong>")
	
	// 斜体
	re = regexp.MustCompile(`\*(.+?)\*`)
	html = re.ReplaceAllString(html, "<em>$1</em>")
	
	// 链接
	re = regexp.MustCompile(`\[(.+?)\]\((.+?)\)`)
	html = re.ReplaceAllString(html, "<a href=\"$2\">$1</a>")
	
	// 列表
	re = regexp.MustCompile(`(?m)^- (.+)$`)
	html = re.ReplaceAllString(html, "<li>$1</li>")
	
	// 段落
	re = regexp.MustCompile(`(?m)^(.+)$`)
	html = re.ReplaceAllString(html, "<p>$1</p>")

	return html
}

// 数字进制转换
func (a *App) ConvertNumber(number string, fromBase int, toBase int) (string, error) {
	// 验证进制
	if fromBase < 2 || fromBase > 36 || toBase < 2 || toBase > 36 {
		return "", fmt.Errorf("进制必须在2-36之间")
	}

	// 解析数字
	num, err := strconv.ParseInt(number, fromBase, 64)
	if err != nil {
		return "", fmt.Errorf("无法解析数字: %v", err)
	}

	// 转换为目标进制
	return strconv.FormatInt(num, toBase), nil
}