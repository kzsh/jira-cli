package cmdcommon

import (
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"

	"github.com/ankitpokhrel/jira-cli/api"
	"github.com/ankitpokhrel/jira-cli/internal/cmdutil"
	"github.com/ankitpokhrel/jira-cli/pkg/jira"
)

const maxSearchResults = 100

func substringFilter(filter, value string, _ int) bool {
	return strings.Contains(strings.ToLower(value), strings.ToLower(filter))
}

// MetadataContext holds the Jira client and project key for fetching metadata.
type MetadataContext struct {
	Client  *jira.Client
	Project string
}

// MetadataFieldOptions is the default set of metadata categories.
var MetadataFieldOptions = []string{"Priority", "Components", "Labels", "FixVersions", "AffectsVersions"}

// MetadataFieldOptionsWithUsers adds user-related fields to MetadataFieldOptions.
var MetadataFieldOptionsWithUsers = []string{
	"Priority", "Reporter", "Assignee",
	"Components", "Labels",
	"FixVersions", "AffectsVersions",
}

// GetMetadata gathers a list of metadata the user wants to add.
func GetMetadata() []*survey.Question {
	return GetMetadataOptions(MetadataFieldOptions)
}

// GetMetadataOptions is like GetMetadata but with a custom option set.
func GetMetadataOptions(options []string) []*survey.Question {
	return []*survey.Question{
		{
			Name: "metadata",
			Prompt: &survey.MultiSelect{
				Message: "What would you like to add?",
				Options: options,
			},
		},
	}
}

func fetchPriorityNames(mc *MetadataContext) []string {
	priorities, err := mc.Client.Priorities()
	if err != nil || len(priorities) == 0 {
		cmdutil.Warn("Unable to fetch priorities from Jira, falling back to free-text input")
		return nil
	}
	names := make([]string, 0, len(priorities))
	for _, p := range priorities {
		names = append(names, p.Name)
	}
	return names
}

func fetchComponentNames(mc *MetadataContext) []string {
	components, err := mc.Client.Components(mc.Project)
	if err != nil || len(components) == 0 {
		cmdutil.Warn("Unable to fetch components from Jira, falling back to free-text input")
		return nil
	}
	names := make([]string, 0, len(components))
	for _, c := range components {
		names = append(names, c.Name)
	}
	return names
}

func fetchVersionNames(mc *MetadataContext) []string {
	versions, err := mc.Client.Release(mc.Project)
	if err != nil || len(versions) == 0 {
		cmdutil.Warn("Unable to fetch versions from Jira, falling back to free-text input")
		return nil
	}
	names := make([]string, 0, len(versions))
	for _, v := range versions {
		names = append(names, v.Name)
	}
	return names
}

func askUserSelect(mc *MetadataContext, label string) (string, error) {
	var ans string

	qs := &survey.Question{
		Name: "user",
		Prompt: &survey.Input{
			Message: label,
			Help:    "Type a name or email and press Tab to search",
			Suggest: userSuggestFunc(mc),
		},
	}
	if err := survey.Ask([]*survey.Question{qs}, &ans); err != nil {
		return "", err
	}
	if idx := strings.Index(ans, " ("); idx > 0 {
		ans = ans[:idx]
	}
	return ans, nil
}

func userSuggestFunc(mc *MetadataContext) func(string) []string {
	return func(toComplete string) []string {
		users, err := api.ProxyUserSearch(mc.Client, &jira.UserSearchOptions{
			Query:      toComplete,
			Project:    mc.Project,
			MaxResults: maxSearchResults,
		})
		if err != nil || len(users) == 0 {
			return nil
		}
		options := make([]string, 0, len(users))
		for _, u := range users {
			if !u.Active {
				continue
			}
			name := u.DisplayName
			if u.Name != "" {
				name += fmt.Sprintf(" (%s)", u.Name)
			}
			options = append(options, name)
		}
		return options
	}
}

//nolint:gocyclo
func handleMetadata(params *CreateParams, mc *MetadataContext) error {
	ans := struct{ Metadata []string }{}
	if err := survey.Ask(GetMetadataOptions(MetadataFieldOptionsWithUsers), &ans); err != nil {
		return err
	}
	if len(ans.Metadata) == 0 {
		return nil
	}

	for _, cat := range ans.Metadata {
		switch cat {
		case "Priority":
			p, err := askPriority(mc)
			if err != nil {
				return err
			}
			if p != "" {
				params.Priority = p
			}
		case "Reporter":
			r, err := askUserSelect(mc, "Reporter:")
			if err != nil {
				return err
			}
			if r != "" {
				params.Reporter = r
			}
		case "Assignee":
			a, err := askUserSelect(mc, "Assignee:")
			if err != nil {
				return err
			}
			if a != "" {
				params.Assignee = a
			}
		case "Components":
			c, err := askComponents(mc)
			if err != nil {
				return err
			}
			if len(c) > 0 {
				params.Components = c
			}
		case "Labels":
			l, err := askLabels()
			if err != nil {
				return err
			}
			if len(l) > 0 {
				params.Labels = l
			}
		case "FixVersions":
			v, err := askVersions(mc, "Fix Versions")
			if err != nil {
				return err
			}
			if len(v) > 0 {
				params.FixVersions = v
			}
		case "AffectsVersions":
			v, err := askVersions(mc, "Affects Versions")
			if err != nil {
				return err
			}
			if len(v) > 0 {
				params.AffectsVersions = v
			}
		}
	}
	return nil
}

func askPriority(mc *MetadataContext) (string, error) {
	var ans string

	if names := fetchPriorityNames(mc); len(names) > 0 {
		qs := &survey.Question{
			Name: "priority",
			Prompt: &survey.Select{
				Message: "Priority",
				Options: names,
				Filter:  substringFilter,
			},
		}
		err := survey.Ask([]*survey.Question{qs}, &ans)
		return ans, err
	}
	qs := &survey.Question{
		Name:   "priority",
		Prompt: &survey.Input{Message: "Priority"},
	}
	err := survey.Ask([]*survey.Question{qs}, &ans)
	return ans, err
}

func askComponents(mc *MetadataContext) ([]string, error) {
	if names := fetchComponentNames(mc); len(names) > 0 {
		var selected []string
		qs := &survey.Question{
			Name: "components",
			Prompt: &survey.MultiSelect{
				Message: "Components",
				Options: names,
				Filter:  substringFilter,
			},
		}
		err := survey.Ask([]*survey.Question{qs}, &selected)
		return selected, err
	}
	var ans string
	qs := &survey.Question{
		Name: "components",
		Prompt: &survey.Input{
			Message: "Components",
			Help:    "Comma separated list of valid components. For eg: BE,FE",
		},
	}
	err := survey.Ask([]*survey.Question{qs}, &ans)
	if err != nil {
		return nil, err
	}
	if ans == "" {
		return nil, nil
	}
	return strings.Split(ans, ","), nil
}

func askLabels() ([]string, error) {
	var ans string
	qs := &survey.Question{
		Name: "labels",
		Prompt: &survey.Input{
			Message: "Labels",
			Help:    "Comma separated list of labels. For eg: backend,urgent",
		},
	}
	err := survey.Ask([]*survey.Question{qs}, &ans)
	if err != nil {
		return nil, err
	}
	if ans == "" {
		return nil, nil
	}
	return strings.Split(ans, ","), nil
}

func askVersions(mc *MetadataContext, label string) ([]string, error) {
	if names := fetchVersionNames(mc); len(names) > 0 {
		var selected []string
		qs := &survey.Question{
			Name: "versions",
			Prompt: &survey.MultiSelect{
				Message: label,
				Options: names,
				Filter:  substringFilter,
			},
		}
		err := survey.Ask([]*survey.Question{qs}, &selected)
		return selected, err
	}
	var ans string
	qs := &survey.Question{
		Name: "versions",
		Prompt: &survey.Input{
			Message: label,
			Help:    "Comma separated list of versions. For eg: v1.0-beta,v2.0",
		},
	}
	err := survey.Ask([]*survey.Question{qs}, &ans)
	if err != nil {
		return nil, err
	}
	if ans == "" {
		return nil, nil
	}
	return strings.Split(ans, ","), nil
}
