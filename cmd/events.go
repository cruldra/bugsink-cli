package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	eventIssueUUID string
	eventOrder     string
	eventCursor    string
)

var eventsCmd = &cobra.Command{
	Use:   "events",
	Short: "管理 Events",
}

var eventsListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出 Events（需要 --issue UUID）",
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.ListEvents(eventIssueUUID, eventOrder, eventCursor)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var eventsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "获取单个 Event 详情",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.GetEvent(args[0])
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var eventsStacktraceCmd = &cobra.Command{
	Use:   "stacktrace <id>",
	Short: "获取 Event 的 Stacktrace（Markdown）",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.GetEventStacktrace(args[0])
		if err != nil {
			return err
		}
		fmt.Println(result)
		return nil
	},
}

func init() {
	eventsListCmd.Flags().StringVar(&eventIssueUUID, "issue", "", "Issue UUID (必填)")
	eventsListCmd.MarkFlagRequired("issue")
	eventsListCmd.Flags().StringVar(&eventOrder, "order", "", "排序: asc 或 desc")
	eventsListCmd.Flags().StringVar(&eventCursor, "cursor", "", "分页游标")

	eventsCmd.AddCommand(eventsListCmd)
	eventsCmd.AddCommand(eventsGetCmd)
	eventsCmd.AddCommand(eventsStacktraceCmd)
	rootCmd.AddCommand(eventsCmd)
}
