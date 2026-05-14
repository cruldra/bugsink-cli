package cmd

import (
	"github.com/cruldra/bugsink-cli/pkg/api"
	"github.com/spf13/cobra"
)

var (
	teamCursor          string
	teamCreateName      string
	teamCreateVisibility string
	teamUpdateName      string
	teamUpdateVisibility string
)

var teamsCmd = &cobra.Command{
	Use:   "teams",
	Short: "管理 Teams",
}

var teamsListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出 Teams",
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.ListTeams(teamCursor)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var teamsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建 Team",
	RunE: func(cmd *cobra.Command, args []string) error {
		input := &api.TeamCreateUpdate{
			Name: teamCreateName,
		}
		if teamCreateVisibility != "" {
			input.Visibility = api.TeamVisibilityEnum(teamCreateVisibility)
		}
		result, err := client.CreateTeam(input)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var teamsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "获取单个 Team",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.GetTeam(args[0])
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var teamsUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "部分更新 Team",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		input := &api.PatchedTeamCreateUpdate{}
		if cmd.Flags().Changed("name") {
			input.Name = &teamUpdateName
		}
		if cmd.Flags().Changed("visibility") {
			v := api.TeamVisibilityEnum(teamUpdateVisibility)
			input.Visibility = &v
		}
		result, err := client.UpdateTeam(args[0], input)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

func init() {
	teamsListCmd.Flags().StringVar(&teamCursor, "cursor", "", "分页游标")

	teamsCreateCmd.Flags().StringVar(&teamCreateName, "name", "", "Team 名称 (必填)")
	teamsCreateCmd.MarkFlagRequired("name")
	teamsCreateCmd.Flags().StringVar(&teamCreateVisibility, "visibility", "", "可见性: joinable, discoverable, hidden")

	teamsUpdateCmd.Flags().StringVar(&teamUpdateName, "name", "", "新名称")
	teamsUpdateCmd.Flags().StringVar(&teamUpdateVisibility, "visibility", "", "新可见性: joinable, discoverable, hidden")

	teamsCmd.AddCommand(teamsListCmd)
	teamsCmd.AddCommand(teamsCreateCmd)
	teamsCmd.AddCommand(teamsGetCmd)
	teamsCmd.AddCommand(teamsUpdateCmd)
	rootCmd.AddCommand(teamsCmd)
}
