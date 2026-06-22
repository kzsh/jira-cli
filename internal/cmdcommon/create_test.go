package cmdcommon

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"

	"github.com/ankitpokhrel/jira-cli/pkg/jira"
)

func TestBuildCreateRequest(t *testing.T) {
	viper.Reset()
	viper.Set("epic.name", "customfield_epicname")
	viper.Set("epic.link", "customfield_epiclink")
	defer viper.Reset()

	subtaskTypes := []*jira.IssueType{
		{Name: "Bug"},
		{Name: "Sub-task", Subtask: true},
	}

	t.Run("standard issue uses epic link, parent and original estimate", func(t *testing.T) {
		params := &CreateParams{IssueType: "Bug", Summary: "s", ParentIssueKey: "PRJ-1", OriginalEstimate: "2h"}
		cr := BuildCreateRequest(params, CreateContext{
			Project:     "PRJ",
			ProjectType: jira.ProjectTypeClassic,
			IssueTypes:  subtaskTypes,
		})

		assert.Equal(t, "Bug", cr.IssueType)
		assert.Equal(t, "PRJ-1", cr.ParentIssueKey)
		assert.Equal(t, "2h", cr.OriginalEstimate)
		assert.Equal(t, "customfield_epiclink", cr.EpicField)
		assert.Empty(t, cr.Name)
	})

	t.Run("standard sub-task resolves the handle", func(t *testing.T) {
		params := &CreateParams{IssueType: "Sub-task", Summary: "s", ParentIssueKey: "PRJ-1"}
		cr := BuildCreateRequest(params, CreateContext{Project: "PRJ", IssueTypes: subtaskTypes})

		assert.Equal(t, "Sub-task", cr.SubtaskField)
	})

	t.Run("classic epic sets name and epic name field", func(t *testing.T) {
		params := &CreateParams{Name: "My Epic", Summary: "s"}
		cr := BuildCreateRequest(params, CreateContext{
			Project:     "PRJ",
			ProjectType: jira.ProjectTypeClassic,
			IsEpic:      true,
		})

		assert.Equal(t, jira.IssueTypeEpic, cr.IssueType)
		assert.Equal(t, "My Epic", cr.Name)
		assert.Equal(t, "customfield_epicname", cr.EpicField)
	})

	t.Run("next-gen epic omits name", func(t *testing.T) {
		params := &CreateParams{Name: "Ignored", Summary: "s"}
		cr := BuildCreateRequest(params, CreateContext{
			Project:     "PRJ",
			ProjectType: jira.ProjectTypeNextGen,
			IsEpic:      true,
		})

		assert.Empty(t, cr.Name)
	})
}
