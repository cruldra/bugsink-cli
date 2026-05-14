package cmd

import (
	"github.com/cruldra/bugsink-cli/pkg/api"
	"github.com/spf13/cobra"
)

var (
	projectTeamUUID string
	projectCursor   string

	projectCreateName       string
	projectCreateTeam       string
	projectCreateVisibility string

	projectUpdateName       string
	projectUpdateTeam       string
	projectUpdateVisibility string
)

var projectsCmd = &cobra.Command{
	Use:   "projects",
	Short: "管理 Projects",
}

var projectsListCmd = &cobra.Command{
	Use:   "list",
	Short: "列出 Projects",
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := client.ListProjects(projectTeamUUID, projectCursor)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var projectsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "创建 Project",
	RunE: func(cmd *cobra.Command, args []string) error {
		input := &api.ProjectCreateUpdate{
			Team: projectCreateTeam,
			Name: projectCreateName,
		}
		if projectCreateVisibility != "" {
			input.Visibility = api.ProjectVisibilityEnum(projectCreateVisibility)
		}
		result, err := client.CreateProject(input)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var projectsGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "获取单个 Project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		result, err := client.GetProject(id)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

var projectsUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "部分更新 Project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		input := &api.PatchedProjectCreateUpdate{}
		if cmd.Flags().Changed("name") {
			input.Name = &projectUpdateName
		}
		if cmd.Flags().Changed("team") {
			input.Team = &projectUpdateTeam
		}
		if cmd.Flags().Changed("visibility") {
			v := api.ProjectVisibilityEnum(projectUpdateVisibility)
			input.Visibility = &v
		}
		result, err := client.UpdateProject(id, input)
		if err != nil {
			return err
		}
		printJSON(result)
		return nil
	},
}

func init() {
	projectsListCmd.Flags().StringVar(&projectTeamUUID, "team", "", "按 Team UUID 过滤")
	projectsListCmd.Flags().StringVar(&projectCursor, "cursor", "", "分页游标")

	projectsCreateCmd.Flags().StringVar(&projectCreateName, "name", "", "项目名称 (必填)")
	projectsCreateCmd.MarkFlagRequired("name")
	projectsCreateCmd.Flags().StringVar(&projectCreateTeam, "team", "", "Team UUID (必填)")
	projectsCreateCmd.MarkFlagRequired("team")
	projectsCreateCmd.Flags().StringVar(&projectCreateVisibility, "visibility", "", "可见性: joinable, discoverable, team_members")

	projectsUpdateCmd.Flags().StringVar(&projectUpdateName, "name", "", "新名称")
	projectsUpdateCmd.Flags().StringVar(&projectUpdateTeam, "team", "", "新 Team UUID")
	projectsUpdateCmd.Flags().StringVar(&projectUpdateVisibility, "visibility", "", "新可见性: joinable, discoverable, team_members")

	projectsCmd.AddCommand(projectsListCmd)
	projectsCmd.AddCommand(projectsCreateCmd)
	projectsCmd.AddCommand(projectsGetCmd)
	projectsCmd.AddCommand(projectsUpdateCmd)
	rootCmd.AddCommand(projectsCmd)
}
