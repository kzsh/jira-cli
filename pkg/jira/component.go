package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// ProjectComponent holds component info for a project.
type ProjectComponent struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Components fetches response from /project/{key}/components endpoint.
func (c *Client) Components(project string) ([]*ProjectComponent, error) {
	path := fmt.Sprintf("/project/%s/components", project)

	res, err := c.GetV2(context.Background(), path, nil)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, ErrEmptyResponse
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return nil, formatUnexpectedResponse(res)
	}

	var out []*ProjectComponent

	err = json.NewDecoder(res.Body).Decode(&out)

	return out, err
}
