package cmd

import (
	"github.com/cruldra/bugsink-cli/pkg/api"
	"github.com/spf13/cobra"
)

var (
	releaseProjectID int
	releaseCursor    string
	releaseVersion   string
	releaseTimestamp string
)

var releasesCmd = &cobra.Command{
	Use:   "releases",
	Short: "管理 Releases",
}

var releasesListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出 Releases（需要 --project）",
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.ListReleases(releaseProjectID, releaseCursor)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var releasesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建 Release",
	RunE: func(cmd *cobra.Command, args []string) error {
		input := &api.ReleaseCreate{
			Project:   releaseProjectID,
			Version:   releaseVersion,
			Timestamp: releaseTimestamp,
		}
		result, err := client.CreateRelease(input)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var releasesGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "获取单个 Release",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.GetRelease(args[0])
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

func init() {
	releasesListCmd.Flags().IntVar(&releaseProjectID, "project", 0, "Project ID (必填)")
	releasesListCmd.MarkFlagRequired("project")
	releasesListCmd.Flags().StringVar(&releaseCursor, "cursor", "", "分页游标")

	releasesCreateCmd.Flags().IntVar(&releaseProjectID, "project", 0, "Project ID (必填)")
	releasesCreateCmd.MarkFlagRequired("project")
	releasesCreateCmd.Flags().StringVar(&releaseVersion, "version", "", "版本号 (必填)")
	releasesCreateCmd.MarkFlagRequired("version")
	releasesCreateCmd.Flags().StringVar(&releaseTimestamp, "timestamp", "", "发布时间 (RFC3339)")

	releasesCmd.AddCommand(releasesListCmd)
	releasesCmd.AddCommand(releasesCreateCmd)
	releasesCmd.AddCommand(releasesGetCmd)
	rootCmd.AddCommand(releasesCmd)
}
