package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/jeanhua/ZanaoCLI/zanao"
	"github.com/spf13/cobra"
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "登录赞哦账号（微信授权 / 手机号或用户名 + 密码）",
	Long: `登录赞哦账号并在本地保存登录态（CLI 与 ZanaoMCP 共用同一份配置）。

支持两种登录方式：
  1. 微信授权登录（推荐，--wechat）：调用网页端 /user/qq/mploginurl 生成登录链接，
     在微信中打开并授权后自动轮询 /user/qq/logincheck 获取 token；Windows 下若小程序已提示
     登录成功但网页端 logincheck 仍返回等待，会尝试从本地微信小程序登录响应中提取新 token。
  2. 账号密码登录：App 端 POST /user/loginpost（用户名/手机号 + 密码，逆向自赞哦 App）。
     登录成功后会自动调用 /app/checkuser 刷新 token 并尝试识别学校别名。

注意：官方 App / 小程序 / 网页均未提供短信验证码登录接口；短信验证码仅用于登录后的手机号验证。
也可以通过 --token 直接导入抓包得到的 X-Sc-Od。

配置读取优先级：环境变量 ZANAO_TOKEN / ZANAO_SCHOOL_ALIAS > 本地配置文件。
配置文件路径：默认 <用户配置目录>/zanao/config.json，可用 ZANAO_CONFIG 覆盖。`,
	Annotations: map[string]string{"skipAuth": "true"},
	Example: `  zanao login --wechat --school scu
  zanao login --username 13800000000 --school scu
  ZANAO_PASSWORD=your_password zanao login --username 13800000000 --school scu
  zanao login --token <X-Sc-Od> --school scu
  zanao login --status`,
	RunE: func(cmd *cobra.Command, args []string) error {
		username, _ := cmd.Flags().GetString("username")
		password, _ := cmd.Flags().GetString("password")
		school, _ := cmd.Flags().GetString("school")
		token, _ := cmd.Flags().GetString("token")
		showStatus, _ := cmd.Flags().GetBool("status")
		wechat, _ := cmd.Flags().GetBool("wechat")
		timeout, _ := cmd.Flags().GetDuration("timeout")

		if showStatus {
			return printAuthStatus()
		}

		if username == "" {
			username = os.Getenv("ZANAO_USERNAME")
		}
		if password == "" {
			password = os.Getenv("ZANAO_PASSWORD")
		}
		if school == "" {
			school = os.Getenv("ZANAO_SCHOOL_ALIAS")
		}
		username = strings.TrimSpace(username)
		school = strings.TrimSpace(school)
		token = strings.TrimSpace(token)

		// 模式一：导入已有 token
		if token != "" {
			auth := zanao.Auth{Token: token, SchoolAlias: school, Username: username}
			if auth.SchoolAlias == "" {
				if info, err := zanao.AppCheckUser(token, ""); err == nil && info.CommunityInfo.AliasName != "" {
					auth.SchoolAlias = info.CommunityInfo.AliasName
				}
			}
			if err := zanao.SaveConfig(auth); err != nil {
				return err
			}
			printLoginResult(auth)
			return verifySavedAuth(auth)
		}

		// 模式二：微信授权登录
		if wechat {
			return runWeChatLogin(school, timeout)
		}

		// 模式三：手机号/用户名 + 密码登录
		if username == "" {
			return fmt.Errorf("请提供手机号/用户名：--username <手机号>（或设置 ZANAO_USERNAME 环境变量）")
		}
		if password == "" {
			fmt.Fprint(os.Stdout, "密码（输入可见，建议改用 ZANAO_PASSWORD 环境变量）: ")
			line, err := bufio.NewReader(os.Stdin).ReadString('\n')
			if err != nil && strings.TrimSpace(line) == "" {
				return fmt.Errorf("读取密码失败: %w", err)
			}
			password = strings.TrimRight(line, "\r\n")
			if password == "" {
				return fmt.Errorf("密码不能为空")
			}
		}

		auth, err := zanao.LoginAndSave(username, password, school)
		if err != nil {
			return err
		}
		printLoginResult(auth)
		return verifySavedAuth(auth)
	},
}

func runWeChatLogin(school string, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = 3 * time.Minute
	}
	sess, err := zanao.StartWeChatLogin(school)
	if err != nil {
		return err
	}
	for {
		fmt.Println("请用微信打开以下链接完成授权（在微信中发送给“文件传输助手”后点击，或粘贴到浏览器地址栏）：")
		fmt.Printf("  %s\n", sess.URL)
		fmt.Println("若链接未能拉起微信小程序，也可直接在微信中打开“赞哦校园集市”小程序（Windows 下会自动读取本地小程序登录结果）。")
		if tryOpenURL(sess.URL) {
			fmt.Println("已尝试通过系统默认方式打开登录链接。")
		}
		fmt.Println("等待微信授权中...")

		deadline := time.Now().Add(timeout)
		expired := false
		for time.Now().Before(deadline) {
			time.Sleep(5 * time.Second)
			status, token, detectedAlias, err := sess.Check()
			if err != nil {
				fmt.Fprintf(os.Stderr, "查询微信授权状态失败: %v\n", err)
				continue
			}
			switch status {
			case 1:
				continue
			case 2:
				if token == "" {
					return fmt.Errorf("微信授权成功但未获取到 token")
				}
				if school == "" && detectedAlias != "" {
					school = detectedAlias
				}
				auth, err := zanao.WeChatLoginAndSave(token, school)
				if err != nil {
					return err
				}
				printLoginResult(auth)
				return verifySavedAuth(auth)
			case 3:
				expired = true
			default:
				fmt.Fprintf(os.Stderr, "未知的微信授权状态: %d\n", status)
			}
			if expired {
				break
			}
		}
		if expired {
			fmt.Println("登录链接已过期，正在重新生成...")
			sess, err = zanao.StartWeChatLogin(school)
			if err != nil {
				return err
			}
			continue
		}
		return fmt.Errorf("等待微信授权超时（%s）", timeout)
	}
}

func tryOpenURL(rawURL string) bool {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL)
	case "darwin":
		cmd = exec.Command("open", rawURL)
	default:
		cmd = exec.Command("xdg-open", rawURL)
	}
	if err := cmd.Start(); err != nil {
		return false
	}
	go func() { _ = cmd.Wait() }()
	return true
}

var logoutCmd = &cobra.Command{
	Use:         "logout",
	Short:       "清除本地保存的登录态",
	Annotations: map[string]string{"skipAuth": "true"},
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := zanao.ClearSavedAuth(); err != nil {
			return err
		}
		fmt.Println("已清除本地保存的登录 token")
		if os.Getenv("ZANAO_TOKEN") != "" {
			fmt.Println("注意：环境变量 ZANAO_TOKEN 仍然生效，如需完全退出请取消设置该变量")
		}
		return nil
	},
}

func printLoginResult(auth zanao.Auth) {
	if jsonOutput {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{
			"ok":           true,
			"username":     auth.Username,
			"school_alias": auth.SchoolAlias,
			"token":        zanao.MaskToken(auth.Token),
		})
		return
	}
	alias := auth.SchoolAlias
	if alias == "" {
		alias = "(未识别，请用 --school 指定)"
	}
	fmt.Printf("登录成功，账号: %s，学校别名: %s\n", auth.Username, alias)
}

func verifySavedAuth(auth zanao.Auth) error {
	if auth.Token == "" {
		return nil
	}
	if auth.SchoolAlias == "" {
		fmt.Println("提示：尚未设置学校别名，请运行 `zanao login --school <学校别名>` 或设置 ZANAO_SCHOOL_ALIAS 环境变量")
		return nil
	}
	info, err := zanao.NewZanaoClient(auth.Token, auth.SchoolAlias).GetUserInfo()
	if err != nil {
		return fmt.Errorf("token 已保存，但使用小程序接口校验失败: %w", err)
	}
	fmt.Printf("登录校验通过：%s\n", info.FriendlyText())
	return nil
}

func printAuthStatus() error {
	auth := zanao.ResolveAuth()
	cfgPath, _ := zanao.ConfigPath()
	fmt.Printf("配置文件: %s\n", cfgPath)
	fmt.Printf("Token: %s\n", zanao.MaskToken(auth.Token))
	fmt.Printf("学校别名: %s\n", auth.SchoolAlias)
	if auth.Username != "" {
		fmt.Printf("账号: %s\n", auth.Username)
	}
	if auth.Token == "" {
		fmt.Println("状态: 未登录")
		return nil
	}
	if auth.SchoolAlias == "" {
		fmt.Println("状态: 已保存 token，但未设置学校别名")
		return nil
	}
	if info, err := zanao.NewZanaoClient(auth.Token, auth.SchoolAlias).GetUserInfo(); err != nil {
		fmt.Printf("状态: 校验失败 (%v)\n", err)
	} else {
		fmt.Printf("状态: 已登录 (%s)\n", info.FriendlyText())
	}
	return nil
}

func init() {
	loginCmd.Flags().StringP("username", "u", "", "手机号或用户名")
	loginCmd.Flags().StringP("password", "p", "", "登录密码（推荐使用 ZANAO_PASSWORD 环境变量或交互输入）")
	loginCmd.Flags().StringP("school", "s", "", "学校别名（如 scu），不填则尝试自动识别")
	loginCmd.Flags().String("token", "", "直接导入已有 token（如抓包得到的 X-Sc-Od）")
	loginCmd.Flags().Bool("wechat", false, "使用微信授权登录（生成微信登录链接并等待授权）")
	loginCmd.Flags().Duration("timeout", 3*time.Minute, "微信授权登录等待超时时间（如 5m）")
	loginCmd.Flags().Bool("status", false, "查看当前登录状态")
}
