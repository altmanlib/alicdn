package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/auth/credentials"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/cdn"
)

// 构建信息，通过ldflags设置
var (
	Version   = "dev"
	BuildTime = "unknown"
	GoVersion = "unknown"
)

// 配置结构体
type Config struct {
	AccessKeyId     string
	AccessKeySecret string
	Region          string
	Name            string // 账号名称
}

// Account stored under ~/.config/alicdn/accounts.json (map key == Name).
type AccountConfig struct {
	Name            string `json:"name"`
	AccessKeyId     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	Region          string `json:"region"`
	Description     string `json:"description"`
	Default         bool   `json:"default"` // which account is used when -account is omitted
}

const (
	DefaultRegion = "cn-hangzhou"
	ConfigDir     = ".config/alicdn"
	AccountsFile  = "accounts.json"
)

func main() {
	// 命令行参数定义
	var (
		urls          = flag.String("urls", "", "要刷新的URL列表，用逗号分隔")
		objectType    = flag.String("type", "File", "刷新类型：File（文件）或 Directory（目录）")
		help          = flag.Bool("help", false, "显示帮助信息")
		version       = flag.Bool("version", false, "显示版本信息")
		queryTask     = flag.String("query", "", "查询刷新任务状态，输入TaskId")
		account       = flag.String("account", "", "账号名；省略则用标记为 default 的账号")
		listAccounts  = flag.Bool("list-accounts", false, "列出所有已配置的账号")
		addAccount    = flag.Bool("add-account", false, "添加新账号")
		removeAccount = flag.String("remove-account", "", "删除指定账号")
		setDefault    = flag.String("set-default", "", "将指定账号设为默认")
	)
	flag.Parse()

	if *help {
		showHelp()
		return
	}

	if *version {
		showVersion()
		return
	}

	// 列出所有账号
	if *listAccounts {
		err := listAllAccounts()
		if err != nil {
			fmt.Printf("列出账号失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// 添加新账号
	if *addAccount {
		err := addNewAccount()
		if err != nil {
			fmt.Printf("添加账号失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// 删除账号
	if *removeAccount != "" {
		err := removeAccountConfig(*removeAccount)
		if err != nil {
			fmt.Printf("删除账号失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *setDefault != "" {
		if err := setDefaultAccount(*setDefault); err != nil {
			fmt.Printf("设置默认账号失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// 加载配置
	config, err := loadConfig(*account)
	if err != nil {
		fmt.Printf("加载配置失败: %v\n", err)
		fmt.Println("请使用 -add-account 添加账号配置")
		os.Exit(1)
	}

	// 创建CDN客户端
	client, err := createCDNClient(config)
	if err != nil {
		fmt.Printf("创建CDN客户端失败: %v\n", err)
		os.Exit(1)
	}

	// 查询任务状态
	if *queryTask != "" {
		err := queryRefreshTask(client, *queryTask)
		if err != nil {
			fmt.Printf("查询任务状态失败: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// 验证参数
	if *urls == "" {
		fmt.Println("错误: 请指定要刷新的URL")
		fmt.Println("使用 -help 查看帮助信息")
		os.Exit(1)
	}

	// 解析URL列表
	urlList := strings.Split(*urls, ",")
	for i, u := range urlList {
		urlList[i] = strings.TrimSpace(u)
	}

	// 验证URL格式
	for _, u := range urlList {
		if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			fmt.Printf("错误: URL格式无效: %s\n", u)
			os.Exit(1)
		}
	}

	// 执行CDN刷新
	err = refreshCDNCache(client, urlList, *objectType, config.Name)
	if err != nil {
		fmt.Printf("刷新失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("CDN刷新请求已提交成功！")
}

// 创建CDN客户端
func createCDNClient(config *Config) (*cdn.Client, error) {
	clientConfig := sdk.NewConfig()
	credential := credentials.NewAccessKeyCredential(config.AccessKeyId, config.AccessKeySecret)
	client, err := cdn.NewClientWithOptions(config.Region, clientConfig, credential)
	if err != nil {
		return nil, fmt.Errorf("创建客户端失败: %v", err)
	}
	return client, nil
}

// 刷新CDN缓存
func refreshCDNCache(client *cdn.Client, urls []string, objectType string, accountName string) error {
	request := cdn.CreateRefreshObjectCachesRequest()
	request.Scheme = "https"
	// 设置要刷新的URL
	request.ObjectPath = strings.Join(urls, "\n")
	request.ObjectType = objectType
	fmt.Printf("正在刷新 %d 个%s...\n", len(urls), getTypeDescription(objectType))
	for i, u := range urls {
		fmt.Printf("  %d. %s\n", i+1, u)
	}
	fmt.Println()

	response, err := client.RefreshObjectCaches(request)
	if err != nil {
		return fmt.Errorf("API调用失败: %v", err)
	}

	if !response.IsSuccess() {
		return fmt.Errorf("刷新失败，HTTP状态码: %d", response.GetHttpStatus())
	}

	fmt.Printf("✅ 刷新任务已提交成功\n")
	fmt.Printf("📋 任务ID: %s\n", response.RefreshTaskId)
	fmt.Printf("🔍 请求ID: %s\n", response.RequestId)
	fmt.Printf("\n💡 使用以下命令查询任务状态:\n")
	fmt.Printf("   alicdn -account %s -query %s\n", accountName, response.RefreshTaskId)

	return nil
}

// 查询刷新任务状态
func queryRefreshTask(client *cdn.Client, taskId string) error {
	request := cdn.CreateDescribeRefreshTasksRequest()
	request.Scheme = "https"
	request.TaskId = taskId

	fmt.Printf("正在查询任务状态: %s\n", taskId)

	response, err := client.DescribeRefreshTasks(request)
	if err != nil {
		return fmt.Errorf("API调用失败: %v", err)
	}

	if !response.IsSuccess() {
		return fmt.Errorf("查询失败，HTTP状态码: %d", response.GetHttpStatus())
	}

	if len(response.Tasks.CDNTask) == 0 {
		fmt.Println("❌ 未找到对应的任务")
		return nil
	}

	task := response.Tasks.CDNTask[0]

	fmt.Printf("\n📋 任务详情:\n")
	fmt.Printf("   任务ID: %s\n", task.TaskId)
	fmt.Printf("   状态: %s %s\n", getStatusIcon(task.Status), task.Status)
	fmt.Printf("   类型: %s\n", getTypeDescription(task.ObjectType))
	fmt.Printf("   创建时间: %s\n", task.CreationTime)
	fmt.Printf("   处理: %s\n", task.Process) // 通常Process表示处理状态或数量
	fmt.Printf("   描述: %s\n", task.Description)

	// 显示刷新的URL
	if task.ObjectPath != "" {
		fmt.Printf("\n🔗 刷新对象:\n")
		paths := strings.Split(task.ObjectPath, "\n")
		for i, path := range paths {
			if strings.TrimSpace(path) != "" {
				fmt.Printf("   %d. %s\n", i+1, path)
			}
		}
	}

	return nil
}

// 获取状态图标
func getStatusIcon(status string) string {
	switch status {
	case "Complete":
		return "✅"
	case "Refreshing":
		return "🔄"
	case "Failed":
		return "❌"
	default:
		return "📋"
	}
}

// 获取类型描述
func getTypeDescription(objectType string) string {
	switch objectType {
	case "File":
		return "文件"
	case "Directory":
		return "目录"
	default:
		return objectType
	}
}

// loadConfig resolves -account (or the marked default) then falls back to env vars.
func loadConfig(accountName string) (*Config, error) {
	accounts, err := loadAllAccounts()
	if err != nil {
		return nil, err
	}

	if len(accounts) > 0 {
		account, err := pickAccount(accounts, accountName)
		if err != nil {
			return nil, err
		}
		return &Config{
			AccessKeyId:     account.AccessKeyId,
			AccessKeySecret: account.AccessKeySecret,
			Region:          account.Region,
			Name:            account.Name,
		}, nil
	}

	// No saved accounts: env vars only (accountName unused as a label).
	config := &Config{
		AccessKeyId:     getEnv("ALI_ACCESS_KEY_ID", ""),
		AccessKeySecret: getEnv("ALI_ACCESS_KEY_SECRET", ""),
		Region:          getEnv("ALI_REGION", DefaultRegion),
		Name:            accountName,
	}
	if config.Name == "" {
		config.Name = "env"
	}
	if config.AccessKeyId == "" || config.AccessKeySecret == "" {
		return nil, fmt.Errorf("缺少 AccessKey：用 -add-account 添加账号，或设置 ALI_ACCESS_KEY_ID / ALI_ACCESS_KEY_SECRET")
	}
	return config, nil
}

// pickAccount selects by name, or the single account with default=true when name is empty.
func pickAccount(accounts map[string]AccountConfig, requested string) (AccountConfig, error) {
	if requested != "" {
		account, ok := accounts[requested]
		if !ok {
			return AccountConfig{}, fmt.Errorf("账号 '%s' 不存在", requested)
		}
		return account, nil
	}

	var defaults []string
	for name, account := range accounts {
		if account.Default {
			defaults = append(defaults, name)
		}
	}
	switch len(defaults) {
	case 1:
		return accounts[defaults[0]], nil
	case 0:
		return AccountConfig{}, fmt.Errorf("未设置默认账号：用 -account <名> 指定，或 -set-default <名>")
	default:
		return AccountConfig{}, fmt.Errorf("存在多个默认账号 (%s)，请用 -set-default <名> 只保留一个", strings.Join(defaults, ", "))
	}
}

// 获取环境变量，支持默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// 显示版本信息
func showVersion() {
	fmt.Printf("🚀 阿里云CDN缓存刷新工具\n")
	fmt.Printf("版本: %s\n", Version)
	fmt.Printf("构建时间: %s\n", BuildTime)
	fmt.Printf("Go版本: %s\n", GoVersion)
	fmt.Printf("基于阿里云官方SDK开发\n")
}

func showHelp() {
	fmt.Println("alicdn — 阿里云 CDN 缓存刷新")
	fmt.Println()
	fmt.Println("用法: alicdn [选项]")
	fmt.Println()
	fmt.Println("选项:")
	fmt.Println("  -urls string           刷新 URL，逗号分隔")
	fmt.Println("  -type string           File（默认）或 Directory")
	fmt.Println("  -account string        账号名；省略则用 default 标记的账号")
	fmt.Println("  -query string          查询刷新任务 TaskId")
	fmt.Println("  -add-account           交互添加账号")
	fmt.Println("  -list-accounts         列出账号（含 default 标记）")
	fmt.Println("  -set-default string    将指定账号设为默认")
	fmt.Println("  -remove-account string 删除账号")
	fmt.Println("  -help / -version")
	fmt.Println()
	fmt.Println("账号: 名称只做区分；是否默认由 accounts.json 的 default 字段决定")
	fmt.Println("配置: ~/.config/alicdn/accounts.json")
	fmt.Println("无账号时可读环境变量 ALI_ACCESS_KEY_ID / ALI_ACCESS_KEY_SECRET / ALI_REGION")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println("  alicdn -add-account")
	fmt.Println("  alicdn -set-default jeep")
	fmt.Println("  alicdn -urls \"https://example.com/a.jpg\"")
	fmt.Println("  alicdn -account arsk -urls \"https://example.com/static/\" -type Directory")
	fmt.Println("  alicdn -query <task-id>")
}

// 获取配置目录路径
func getConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configDir := filepath.Join(homeDir, ConfigDir)

	// 确保配置目录存在
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}

	return configDir, nil
}

// 获取账号配置文件路径
func getAccountsFilePath() (string, error) {
	configDir, err := getConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, AccountsFile), nil
}

func loadAllAccounts() (map[string]AccountConfig, error) {
	accountsFile, err := getAccountsFilePath()
	if err != nil {
		return nil, err
	}

	if _, err := os.Stat(accountsFile); os.IsNotExist(err) {
		return make(map[string]AccountConfig), nil
	}

	data, err := os.ReadFile(accountsFile)
	if err != nil {
		return nil, err
	}

	var accounts map[string]AccountConfig
	if err := json.Unmarshal(data, &accounts); err != nil {
		return nil, err
	}
	if accounts == nil {
		accounts = make(map[string]AccountConfig)
	}

	accounts, changed := normalizeAccounts(accounts)
	if changed {
		if err := saveAllAccounts(accounts); err != nil {
			return nil, err
		}
	}
	return accounts, nil
}

// normalizeAccounts keeps map key == Name, and migrates legacy files with no default flag.
// Legacy shape: map key "default" was the default slot; json name could be a real label (e.g. jeep).
func normalizeAccounts(accounts map[string]AccountConfig) (map[string]AccountConfig, bool) {
	changed := false

	defaultCount := 0
	for _, account := range accounts {
		if account.Default {
			defaultCount++
		}
	}

	if defaultCount == 0 {
		if account, ok := accounts["default"]; ok {
			label := account.Name
			if label == "" || label == "default" {
				label = "default"
				account.Name = label
				account.Default = true
				accounts["default"] = account
			} else {
				// key was the default marker; rename entry to the real name
				delete(accounts, "default")
				account.Name = label
				account.Default = true
				accounts[label] = account
			}
			changed = true
		} else if len(accounts) == 1 {
			for key, account := range accounts {
				account.Default = true
				accounts[key] = account
			}
			changed = true
		}
	}

	for key, account := range accounts {
		if account.Name != key {
			account.Name = key
			accounts[key] = account
			changed = true
		}
	}
	return accounts, changed
}

func saveAllAccounts(accounts map[string]AccountConfig) error {
	accountsFile, err := getAccountsFilePath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(accounts, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(accountsFile, data, 0600)
}

func markDefault(accounts map[string]AccountConfig, name string) error {
	if _, ok := accounts[name]; !ok {
		return fmt.Errorf("账号 '%s' 不存在", name)
	}
	for key, account := range accounts {
		account.Default = key == name
		accounts[key] = account
	}
	return nil
}

func setDefaultAccount(name string) error {
	accounts, err := loadAllAccounts()
	if err != nil {
		return err
	}
	if err := markDefault(accounts, name); err != nil {
		return err
	}
	if err := saveAllAccounts(accounts); err != nil {
		return err
	}
	fmt.Printf("✅ 默认账号已设为 '%s'\n", name)
	return nil
}

func listAllAccounts() error {
	accounts, err := loadAllAccounts()
	if err != nil {
		return err
	}

	if len(accounts) == 0 {
		fmt.Println("暂无已配置的账号")
		fmt.Println("使用 -add-account 添加新账号")
		return nil
	}

	fmt.Printf("已配置的账号 (%d 个):\n\n", len(accounts))
	for name, account := range accounts {
		mark := ""
		if account.Default {
			mark = " [default]"
		}
		fmt.Printf("账号: %s%s\n", name, mark)
		fmt.Printf("  地区: %s\n", account.Region)
		if account.Description != "" {
			fmt.Printf("  描述: %s\n", account.Description)
		}
		fmt.Printf("  AccessKey: %s\n", account.AccessKeyId)
		fmt.Println()
	}
	return nil
}

func addNewAccount() error {
	fmt.Println("添加新账号")
	fmt.Println()

	var account AccountConfig

	fmt.Print("账号名称: ")
	fmt.Scanln(&account.Name)
	if account.Name == "" {
		return fmt.Errorf("账号名称不能为空")
	}

	accounts, err := loadAllAccounts()
	if err != nil {
		return err
	}
	if _, exists := accounts[account.Name]; exists {
		return fmt.Errorf("账号 '%s' 已存在", account.Name)
	}

	fmt.Print("AccessKeyId: ")
	fmt.Scanln(&account.AccessKeyId)
	if account.AccessKeyId == "" {
		return fmt.Errorf("AccessKeyId 不能为空")
	}

	fmt.Print("AccessKeySecret: ")
	fmt.Scanln(&account.AccessKeySecret)
	if account.AccessKeySecret == "" {
		return fmt.Errorf("AccessKeySecret 不能为空")
	}

	fmt.Printf("地区 (默认 %s): ", DefaultRegion)
	fmt.Scanln(&account.Region)
	if account.Region == "" {
		account.Region = DefaultRegion
	}

	fmt.Print("描述 (可选): ")
	fmt.Scanln(&account.Description)

	if len(accounts) == 0 {
		account.Default = true
	} else {
		fmt.Print("设为默认账号? [y/N]: ")
		var ans string
		fmt.Scanln(&ans)
		ans = strings.ToLower(strings.TrimSpace(ans))
		account.Default = ans == "y" || ans == "yes"
	}

	accounts[account.Name] = account
	if account.Default {
		_ = markDefault(accounts, account.Name)
	}
	if err := saveAllAccounts(accounts); err != nil {
		return err
	}

	fmt.Printf("账号 '%s' 已添加\n", account.Name)
	if account.Default {
		fmt.Println("已设为默认账号（省略 -account 时使用）")
	}
	fmt.Printf("示例: alicdn -account %s -urls \"https://example.com/file.jpg\"\n", account.Name)
	return nil
}

func removeAccountConfig(accountName string) error {
	accounts, err := loadAllAccounts()
	if err != nil {
		return err
	}

	removed, exists := accounts[accountName]
	if !exists {
		return fmt.Errorf("账号 '%s' 不存在", accountName)
	}
	delete(accounts, accountName)

	if removed.Default && len(accounts) == 1 {
		for key, account := range accounts {
			account.Default = true
			accounts[key] = account
			fmt.Printf("已自动将 '%s' 设为默认账号\n", key)
		}
	} else if removed.Default && len(accounts) > 1 {
		fmt.Println("提示: 默认账号已删除，请用 -set-default <名> 指定新的默认")
	}

	if err := saveAllAccounts(accounts); err != nil {
		return err
	}
	fmt.Printf("账号 '%s' 已删除\n", accountName)
	return nil
}
