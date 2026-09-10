package cmd

import (
	"fmt"
	"net/url"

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

var issuesResolveCmd = &cobra.Command{
	Use:   "resolve <id>",
	Short: "标记 Issue 为已解决（复发时自动重开）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.ResolveIssue(args[0])
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var issuesDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "删除单个 Issue（不可恢复）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := client.DeleteIssue(args[0]); err != nil {
			return err
		}
		fmt.Printf("已删除 Issue %s\n", args[0])
		return nil
	},
}

var (
	clearProjectID int
	clearAll       bool
	clearYes       bool
)

var issuesClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "清空 Issues（不可恢复）",
	RunE: func(cmd *cobra.Command, args []string) error {
		if clearAll == (clearProjectID != 0) {
			return fmt.Errorf("请在 --project <id> 和 --all 中指定一个")
		}

		var projectIDs []int
		if clearAll {
			cursor := ""
			for {
				page, err := client.ListProjects("", cursor)
				if err != nil {
					return err
				}
				for _, p := range page.Results {
					projectIDs = append(projectIDs, p.ID)
				}
				if page.Next == nil {
					break
				}
				next, err := url.Parse(*page.Next)
				if err != nil {
					return fmt.Errorf("解析分页地址失败: %w", err)
				}
				cursor = next.Query().Get("cursor")
			}
		} else {
			projectIDs = []int{clearProjectID}
		}

		if !clearYes {
			fmt.Printf("将永久删除 %d 个项目下的所有 Issues，输入 yes 确认: ", len(projectIDs))
			var answer string
			fmt.Scanln(&answer)
			if answer != "yes" {
				fmt.Println("已取消")
				return nil
			}
		}

		for _, pid := range projectIDs {
			deleted := 0
			for {
				page, err := client.ListIssues(pid, "", "", "")
				if err != nil {
					return err
				}
				if len(page.Results) == 0 {
					break
				}
				for _, issue := range page.Results {
					if err := client.DeleteIssue(issue.ID); err != nil {
						return fmt.Errorf("删除 Issue %s 失败: %w", issue.ID, err)
					}
					deleted++
				}
			}
			fmt.Printf("项目 %d: 已删除 %d 个 Issues\n", pid, deleted)
		}
		return nil
	},
}

func init() {
	issuesListCmd.Flags().IntVar(&issueProjectID, "project", 0, "Project ID (必填)")
	issuesListCmd.MarkFlagRequired("project")
	issuesListCmd.Flags().StringVar(&issueOrder, "order", "", "排序: asc 或 desc")
	issuesListCmd.Flags().StringVar(&issueSort, "sort", "", "排序字段: digest_order 或 last_seen")
	issuesListCmd.Flags().StringVar(&issueCursor, "cursor", "", "分页游标")

	issuesClearCmd.Flags().IntVar(&clearProjectID, "project", 0, "只清空该 Project 的 Issues")
	issuesClearCmd.Flags().BoolVar(&clearAll, "all", false, "清空所有 Project 的 Issues")
	issuesClearCmd.Flags().BoolVar(&clearYes, "yes", false, "跳过确认")

	issuesCmd.AddCommand(issuesListCmd)
	issuesCmd.AddCommand(issuesGetCmd)
	issuesCmd.AddCommand(issuesResolveCmd)
	issuesCmd.AddCommand(issuesDeleteCmd)
	issuesCmd.AddCommand(issuesClearCmd)
	rootCmd.AddCommand(issuesCmd)
}
