package create

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ankitpokhrel/jira-cli/internal/cmdcommon"
)

func writeTempFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "ticket.yml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func TestLoadTicketFile(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		content  string
		wantErr  bool
		expected *ticketFile
	}{
		{
			name: "it parses a full file",
			content: `type: Bug
summary: Login fails
parent: PRJ-1
priority: High
reporter: jdoe
assignee: asmith
body: |
  line one
  line two
labels:
  - urgent
  - backend
components:
  - API
fix_versions:
  - v2.0
affects_versions:
  - v1.9
original_estimate: 2h
custom:
  story-points: "3"
`,
			expected: &ticketFile{
				Type:             "Bug",
				Summary:          "Login fails",
				Parent:           "PRJ-1",
				Priority:         "High",
				Reporter:         "jdoe",
				Assignee:         "asmith",
				Body:             "line one\nline two\n",
				Labels:           []string{"urgent", "backend"},
				Components:       []string{"API"},
				FixVersions:      []string{"v2.0"},
				AffectsVersions:  []string{"v1.9"},
				OriginalEstimate: "2h",
				Custom:           map[string]string{"story-points": "3"},
			},
		},
		{
			name:     "it parses a partial file",
			content:  "summary: Only summary\n",
			expected: &ticketFile{Summary: "Only summary"},
		},
		{
			name:    "it rejects an unknown field",
			content: "summary: x\nunknown_field: y\n",
			wantErr: true,
		},
		{
			name:    "it rejects invalid yaml",
			content: "summary: : :\n\t- bad",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		tc := tc

		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tf, err := loadTicketFile(writeTempFile(t, tc.content))
			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.expected, tf)
		})
	}
}

func TestApplyTo(t *testing.T) {
	t.Parallel()

	noFlagsChanged := func(string) bool { return false }

	t.Run("it fills empty params from the file", func(t *testing.T) {
		t.Parallel()

		tf := &ticketFile{
			Type:    "Bug",
			Summary: "From file",
			Labels:  []string{"a", "b"},
			Custom:  map[string]string{"sp": "3"},
		}
		p := &cmdcommon.CreateParams{}
		tf.applyTo(p, noFlagsChanged)

		assert.Equal(t, "Bug", p.IssueType)
		assert.Equal(t, "From file", p.Summary)
		assert.Equal(t, []string{"a", "b"}, p.Labels)
		assert.Equal(t, map[string]string{"sp": "3"}, p.CustomFields)
	})

	t.Run("it lets explicit flags win over file values", func(t *testing.T) {
		t.Parallel()

		tf := &ticketFile{Type: "Bug", Summary: "From file"}
		p := &cmdcommon.CreateParams{IssueType: "Task", Summary: "From flag"}
		changed := func(flag string) bool { return flag == "type" || flag == "summary" }
		tf.applyTo(p, changed)

		assert.Equal(t, "Task", p.IssueType)
		assert.Equal(t, "From flag", p.Summary)
	})

	t.Run("it does not overwrite an existing custom field", func(t *testing.T) {
		t.Parallel()

		tf := &ticketFile{Custom: map[string]string{"sp": "3", "team": "x"}}
		p := &cmdcommon.CreateParams{CustomFields: map[string]string{"sp": "9"}}
		tf.applyTo(p, noFlagsChanged)

		assert.Equal(t, "9", p.CustomFields["sp"])
		assert.Equal(t, "x", p.CustomFields["team"])
	})
}
