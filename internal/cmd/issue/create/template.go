package create

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	templateHelp = `Print a commented YAML skeleton that can be filled in and passed
to "jira issue create --from-file" for review-then-create workflows.`

	templateExamples = `# Print the skeleton to stdout
$ jira issue create template

# Save it for review and later creation
$ jira issue create template > ticket.yml
$ jira issue create --from-file ticket.yml --no-input`

	ticketSkeleton = `# Ticket definition for "jira issue create --from-file".
# Remove the fields you do not need. Strings may be quoted or left bare.
%stype: Task                # required (non-interactive): issue type, e.g. Bug, Task, Story
summary: ""               # required: short title
# parent: PRJ-123         # epic link, or parent key when creating a sub-task
# priority: ""            # e.g. High, Medium, Low
# reporter: ""            # username, email or display name
# assignee: ""            # username, email or display name
# body: |                 # multiline description
#   Steps to reproduce...
# labels:
#   - backend
# components:
#   - API
# fix_versions:
#   - v2.0
# affects_versions:
#   - v1.9
# original_estimate: ""   # e.g. 2h, 1d
# custom:                 # custom field handles -> values
#   story-points: "3"
`
)

// NewCmdCreateTemplate returns the "create template" scaffold subcommand.
func NewCmdCreateTemplate() *cobra.Command {
	return &cobra.Command{
		Use:     "template",
		Short:   "Print a YAML template for --from-file",
		Long:    templateHelp,
		Example: templateExamples,
		Run:     runTemplate,
	}
}

func runTemplate(_ *cobra.Command, _ []string) {
	fmt.Printf(ticketSkeleton, issueTypeHint())
}

// issueTypeHint returns a comment line listing the configured issue types, if
// any, to help the user pick a valid value. Returns "" when none are known.
func issueTypeHint() string {
	types, ok := viper.Get("issue.types").([]interface{})
	if !ok {
		return ""
	}
	var names []string
	for _, t := range types {
		tp, ok := t.(map[string]interface{})
		if !ok {
			continue
		}
		if name, ok := tp["name"].(string); ok && name != "" {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	return fmt.Sprintf("# available types: %s\n", strings.Join(names, ", "))
}
