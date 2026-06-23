package jira

import (
	"context"
	"encoding/json"
	"net/http"
)

// Priority holds priority info.
type Priority struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Priorities fetches response from /priority endpoint.
func (c *Client) Priorities() ([]*Priority, error) {
	res, err := c.GetV2(context.Background(), "/priority", nil)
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

	var out []*Priority

	err = json.NewDecoder(res.Body).Decode(&out)

	return out, err
}
