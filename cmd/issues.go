package cmd

import (
	"github.com/spf13/cobra"
)

var (
	issueProjectID int
	issueOrder     string
	issueSort      string
	issueCursor    string
)

var issuesCmd = &cobra.Command{
	Use:   "issues",
	Short: "管理 Issues",
}

var issuesListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出 Issues（需要 --project）",
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.ListIssues(issueProjectID, issueOrder, issueSort, issueCursor)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var issuesGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "获取单个 Issue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.GetIssue(args[0])
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

func init() {
	issuesListCmd.Flags().IntVar(&issueProjectID, "project", 0, "Project ID (必填)")
	issuesListCmd.MarkFlagRequired("project")
	issuesListCmd.Flags().StringVar(&issueOrder, "order", "", "排序: asc 或 desc")
	issuesListCmd.Flags().StringVar(&issueSort, "sort", "", "排序字段: digest_order 或 last_seen")
	issuesListCmd.Flags().StringVar(&issueCursor, "cursor", "", "分页游标")

	issuesCmd.AddCommand(issuesListCmd)
	issuesCmd.AddCommand(issuesGetCmd)
	rootCmd.AddCommand(issuesCmd)
}
