package cmd

import (
	"fmt"
	"os"

	"github.com/jeanhua/ZanaoCLI/zanao"
	"github.com/spf13/cobra"
)

var jsonOutput bool
var currentAuth zanao.Auth

var rootCmd = &cobra.Command{
	Use:   "zanao",
	Short: "赞哦校园集市 CLI",
	Long:  "赞哦校园集市命令行工具，支持浏览、发布、评论等操作。",
	Example: `  zanao login --username 13800000000 --school scu
  zanao posts hot
  zanao posts search --keyword '二手书'
  zanao user info
  zanao posts hot --json`,
	SilenceUsage: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Annotations["skipAuth"] == "true" {
			return nil
		}
		// 支持：环境变量（ZANAO_TOKEN / ZANAO_SCHOOL_ALIAS）> 本地配置（zanao login 保存）
		// 若只提供 ZANAO_USERNAME + ZANAO_PASSWORD，会自动调用 App 登录接口获取 token。
		auth, err := zanao.EnsureAuth()
		if err != nil {
			return err
		}
		if auth.Token == "" {
			return fmt.Errorf("未登录：请先运行 `zanao login --wechat` 微信授权登录，或运行 `zanao login --username <手机号/用户名>` 密码登录，或设置 ZANAO_TOKEN / ZANAO_SCHOOL_ALIAS 环境变量\n（也可设置 ZANAO_USERNAME / ZANAO_PASSWORD 自动登录）")
		}
		if auth.SchoolAlias == "" {
			return fmt.Errorf("未设置学校别名：请运行 `zanao login --school <学校别名>`，或设置 ZANAO_SCHOOL_ALIAS 环境变量（例如：scu）")
		}
		currentAuth = auth
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "以 JSON 格式输出")
	rootCmd.AddCommand(postsCmd)
	rootCmd.AddCommand(commentCmd)
	rootCmd.AddCommand(userCmd)
	rootCmd.AddCommand(categoriesCmd)
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
}

func getClient() *zanao.ZanaoClient {
	auth := currentAuth
	if auth.Token == "" {
		auth, _ = zanao.EnsureAuth()
	}
	return zanao.NewZanaoClient(auth.Token, auth.SchoolAlias)
}
