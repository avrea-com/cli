package commands

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/avrea-com/cli/output"
	"github.com/spf13/cobra"
)

var workflowGroupFields = []string{"workflow_id", "name", "path", "repository", "repository_id", "group_id", "group_path"}

func newWorkflowGroup(d Dependencies) *cobra.Command {
	c := &cobra.Command{Use: "group", Short: "Set or clear the group a workflow's jobs are charged to."}
	c.AddCommand(newWorkflowGroupChange(d, true), newWorkflowGroupChange(d, false))
	return c
}

// newWorkflowGroupChange is `workflow group set`, or `workflow group clear`
// when set is false.
func newWorkflowGroupChange(d Dependencies, set bool) *cobra.Command {
	var org, repo string
	var o jsonOptions
	c := &cobra.Command{Use: "clear WORKFLOW", Short: "Clear the group a workflow's jobs are charged to.", Args: positionalArguments("WORKFLOW")}
	verb := "clear"
	if set {
		c.Use, c.Short, c.Args = "set WORKFLOW GROUP", "Charge a workflow's new jobs to a group.", positionalArguments("WORKFLOW", "GROUP")
		verb = "set"
	}
	orgFlag(c, &org)
	c.Flags().StringVarP(&repo, "repo", "R", "", "Repository name or ID; otherwise detect from Git.")
	o.flags(c)
	c.RunE = run(func(cmd *cobra.Command, args []string) error {
		value := ""
		if set {
			var err error
			if value, err = groupReference(args[1], "GROUP"); err != nil {
				return err
			}
		}
		if done, err := o.prepare(cmd, d, workflowGroupFields); done || err != nil {
			return err
		}
		cfg, api, id, err := peopleContext(cmd.Context(), d, org, "A workflow's group is")
		if err != nil {
			return err
		}
		// Only a GitHub Actions workflow takes a group, so another
		// provider's workflow of the same name is not a candidate.
		workflow, err := resolveWorkflow(cmd.Context(), d, cfg, api, id, repo, args[0], "github_actions", true)
		if err != nil {
			return err
		}
		// A cleared workflow names no group: group stays empty.
		var group groupRef
		rerun := []string{workflow}
		if set {
			if group, err = findGroup(cmd.Context(), cfg, api, id, value, "GROUP"); err != nil {
				return err
			}
			rerun = append(rerun, group.id)
		}
		body := map[string]any{"group_id": nil}
		if set {
			body["group_id"] = group.id
		}
		record, err := api.DataRecord(cmd.Context(), http.MethodPut, "/orgs/"+url.PathEscape(id)+"/workflows/"+url.PathEscape(workflow)+"/attribution-context", body)
		if err == nil {
			// An answer for another workflow, or naming another group or none,
			// cannot say this change applied.
			if _, ok := record["attribution_context_group_id"]; !ok || fieldText(record, "workflow_id") != workflow || fieldText(record, "attribution_context_group_id") != group.id {
				err = errors.New("unexpected API response: the answer names another workflow or group than the one requested")
			}
		}
		if err != nil {
			return groupFailure(cfg, err, groupRefusal{
				action:   verb + " the workflow's group",
				notFound: "The workflow or the group may not exist, or may be hidden from you; only GitHub Actions workflows in repositories you can read take a group. Setting a workflow's group may also not be available with this credential, organization or server.",
				unknown:  "Rerun " + avrCommand("workflow group "+verb, id, rerun...) + " to apply it: repeating the change is safe.",
			})
		}
		result := map[string]any{
			"workflow_id": record["workflow_id"], "name": record["name"], "path": record["path"],
			"repository": record["repository_full_name"], "repository_id": record["repository_id"],
			"group_id": record["attribution_context_group_id"], "group_path": group.pathValue(),
		}
		if cmd.Flags().Changed("json") {
			return o.record(cmd, d, result, workflowGroupFields)
		}
		named := workflow
		if name := fieldText(record, "name"); name != "" {
			if repository := fieldText(record, "repository_full_name"); repository != "" {
				name += " in " + repository
			}
			named = name + " (" + workflow + ")"
		}
		line := "Cleared the group of workflow " + output.CellText(named) + ": its new jobs are charged by the group membership of the person who triggers them."
		if set {
			line = "Set the group of workflow " + output.CellText(named) + " to " + output.CellText(group.display()) + ": its new jobs are charged to that group."
		}
		_, err = fmt.Fprintln(d.Out, line)
		return err
	})
	return c
}
