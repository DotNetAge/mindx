package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/DotNetAge/mindx/pkg/rpc"
	"github.com/spf13/cobra"
)

// loginCmd 设备码授权登录（无头 / 无界面实例用）：daemon 发起设备码流程，
// 授权链接打印到终端，主人在另一台已登录设备的浏览器完成确认；daemon 后台
// 轮询收口并绑定本机设备身份，本命令只观察编排状态直到 done / error / 超时。
var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "通过设备码授权登录 MindX 账号（无头服务器实例用）",
	Long: `在没有图形界面的服务器上，为本机 daemon 绑定你的 MindX 账号。

运行后终端会给出一条授权链接：在另一台已登录 MindX 的设备浏览器打开并确认，
本机即完成登录，设备会出现在你的账号设备列表中。授权由后台守护进程完成，
本命令等待结果期间可以保持运行；关闭后再次运行 'mindx login' 即可继续。`,
	Args: cobra.NoArgs,
	RunE: runLogin,
}

func init() {
	loginCmd.Flags().String("provider", "", "第三方登录方式（留空走官网确认页）")
	loginCmd.Flags().Bool("json", false, "输出结构化 JSON")
	rootCmd.AddCommand(loginCmd)
}

func runLogin(cmd *cobra.Command, args []string) error {
	provider, _ := cmd.Flags().GetString("provider")
	useJSON, _ := cmd.Flags().GetBool("json")

	cl, err := rpc.Dial(daemonAddr)
	if err != nil {
		return fmt.Errorf("无法连接守护进程：%w", err)
	}
	defer func() { _ = cl.Close() }()

	// 发起设备码流程；受理即返回授权链接与有效期，收口由 daemon 后台轮询完成。
	raw, err := cl.MarketDeviceLogin(provider)
	if err != nil {
		return fmt.Errorf("发起授权失败：%w", err)
	}
	var started struct {
		Status    string `json:"status"`
		ExpiresIn int    `json:"expires_in"`
		AuthURL   string `json:"auth_url"`
	}
	if err := json.Unmarshal(raw, &started); err != nil {
		return fmt.Errorf("授权响应无法识别：%w", err)
	}

	authURL := started.AuthURL
	expiresIn := started.ExpiresIn
	if expiresIn <= 0 {
		expiresIn = 600
	}

	// 发起响应未带链接时，从状态快照补取一次。
	if authURL == "" {
		if raw, err := cl.MarketDeviceStatus(); err == nil {
			var st struct {
				AuthURL string `json:"auth_url"`
			}
			_ = json.Unmarshal(raw, &st)
			authURL = st.AuthURL
		}
	}

	if !useJSON {
		fmt.Println("正在为这台设备申请 MindX 账号授权。")
		if authURL != "" {
			fmt.Println("\n请在另一台已登录的设备浏览器打开：")
			fmt.Printf("  %s\n", authURL)
			fmt.Println("\n在页面上确认授权后，本命令会自动完成登录。")
		} else {
			fmt.Println("（未返回授权链接，稍后通过状态查询等待授权结果）")
		}
	}

	deadline := time.Now().Add(time.Duration(expiresIn) * time.Second)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		raw, err := cl.MarketDeviceStatus()
		if err != nil {
			return fmt.Errorf("查询授权状态失败：%w", err)
		}
		var st struct {
			Status  string         `json:"status"`
			Error   string         `json:"error"`
			AuthURL string         `json:"auth_url"`
			User    map[string]any `json:"user"`
		}
		_ = json.Unmarshal(raw, &st)

		switch st.Status {
		case "done":
			if useJSON {
				printMarketJSON(raw)
			} else {
				name := accountDisplayName(st.User)
				fmt.Printf("\n已登录 MindX 账号：%s\n", name)
			}
			return nil
		case "error":
			msg := st.Error
			if msg == "" {
				msg = "授权失败，请重新运行 mindx login"
			}
			return fmt.Errorf("%s", msg)
		}

		if time.Now().After(deadline) {
			return fmt.Errorf("授权已超时，请重新运行 mindx login")
		}
		<-ticker.C
	}
}

// accountDisplayName 从用户档案取可读称呼：昵称优先，回落登录名。
func accountDisplayName(user map[string]any) string {
	if user == nil {
		return "（未知账号）"
	}
	if name, _ := user["nick_name"].(string); name != "" {
		return name
	}
	if login, _ := user["login"].(string); login != "" {
		return login
	}
	return "（未知账号）"
}
