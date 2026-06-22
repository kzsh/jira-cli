package create

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/ankitpokhrel/jira-cli/internal/cmdcommon"
	"github.com/ankitpokhrel/jira-cli/internal/cmdutil"
)

// ticketFile is the YAML representation of an issue used by the --from-file flag.
// Field names mirror the long flag names so the mapping is self-documenting.
type ticketFile struct {
	Type             string            `yaml:"type"`
	Summary          string            `yaml:"summary"`
	Parent           string            `yaml:"parent"`
	Priority         string            `yaml:"priority"`
	Reporter         string            `yaml:"reporter"`
	Assignee         string            `yaml:"assignee"`
	Body             string            `yaml:"body"`
	Labels           []string          `yaml:"labels"`
	Components       []string          `yaml:"components"`
	FixVersions      []string          `yaml:"fix_versions"`
	AffectsVersions  []string          `yaml:"affects_versions"`
	OriginalEstimate string            `yaml:"original_estimate"`
	Custom           map[string]string `yaml:"custom"`
}

// loadTicketFile reads and strictly parses a ticket YAML file. The path may be
// "-" or empty to read from standard input (handled by cmdutil.ReadFile).
// Unknown fields are rejected to catch typos before a ticket is created.
func loadTicketFile(path string) (*ticketFile, error) {
	data, err := cmdutil.ReadFile(path)
	if err != nil {
		return nil, err
	}

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	var tf ticketFile
	if err := dec.Decode(&tf); err != nil {
		return nil, fmt.Errorf("invalid ticket file: %w", err)
	}

	return &tf, nil
}

// applyTo merges the ticket file into params. The changed predicate reports
// whether a given flag was explicitly set on the command line; when it returns
// true the flag value wins and the corresponding file value is ignored.
func (tf *ticketFile) applyTo(p *cmdcommon.CreateParams, changed func(flag string) bool) {
	stringFields := []struct {
		flag string
		val  string
		dest *string
	}{
		{"type", tf.Type, &p.IssueType},
		{"summary", tf.Summary, &p.Summary},
		{"parent", tf.Parent, &p.ParentIssueKey},
		{"priority", tf.Priority, &p.Priority},
		{"reporter", tf.Reporter, &p.Reporter},
		{"assignee", tf.Assignee, &p.Assignee},
		{"body", tf.Body, &p.Body},
		{"original-estimate", tf.OriginalEstimate, &p.OriginalEstimate},
	}
	for _, f := range stringFields {
		if f.val != "" && !changed(f.flag) {
			*f.dest = f.val
		}
	}

	arrayFields := []struct {
		flag string
		val  []string
		dest *[]string
	}{
		{"label", tf.Labels, &p.Labels},
		{"component", tf.Components, &p.Components},
		{"fix-version", tf.FixVersions, &p.FixVersions},
		{"affects-version", tf.AffectsVersions, &p.AffectsVersions},
	}
	for _, f := range arrayFields {
		if len(f.val) > 0 && !changed(f.flag) {
			*f.dest = f.val
		}
	}

	tf.applyCustom(p)
}

// applyCustom merges custom fields without overwriting values already set via flags.
func (tf *ticketFile) applyCustom(p *cmdcommon.CreateParams) {
	if len(tf.Custom) == 0 {
		return
	}
	if p.CustomFields == nil {
		p.CustomFields = make(map[string]string)
	}
	for k, v := range tf.Custom {
		if _, ok := p.CustomFields[k]; !ok {
			p.CustomFields[k] = v
		}
	}
}
