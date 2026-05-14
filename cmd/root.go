package cmd

import (
	"fmt"
	"os"

	"github.com/cruldra/bugsink-cli/pkg/api"
	"github.com/spf13/cobra"
)

var (
	baseURL string
	token   string
	client  *api.Client
)

var rootCmd = &cobra.Command{
	Use:   "bugsink-cli",
	Short: "Bugsink API CLI",
	Long:  "命令行工具，用于与 Bugsink 错误追踪 API 交互。",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		client, err = api.NewClient(baseURL, token)
		if err != nil {
			return err
		}
		if token == "" {
			return fmt.Errorf("请通过 --token 或 BUGSINK_TOKEN 环境变量提供认证令牌")
		}
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	defaultToken := os.Getenv("BUGSINK_TOKEN")
	defaultURL := os.Getenv("BUGSINK_URL")
	if defaultURL == "" {
		defaultURL = "http://localhost:8000"
	}

	rootCmd.PersistentFlags().StringVarP(&baseURL, "url", "u", defaultURL, "Bugsink API 地址")
	rootCmd.PersistentFlags().StringVarP(&token, "token", "t", defaultToken, "认证 Bearer Token")
}
