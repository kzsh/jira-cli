package jira

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestComponents(t *testing.T) {
	var unexpectedStatusCode bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/rest/api/2/project/TEST/components", r.URL.Path)

		if unexpectedStatusCode {
			w.WriteHeader(http.StatusInternalServerError)
		} else {
			resp, err := os.ReadFile("./testdata/components.json")
			assert.NoError(t, err)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(resp)
		}
	}))
	defer server.Close()

	client := NewClient(Config{Server: server.URL}, WithTimeout(3))

	actual, err := client.Components("TEST")
	assert.NoError(t, err)

	expected := []*ProjectComponent{
		{ID: "10000", Name: "API"},
		{ID: "10001", Name: "Frontend"},
		{ID: "10002", Name: "Authentication"},
	}
	assert.Equal(t, expected, actual)

	unexpectedStatusCode = true
	_, err = client.Components("TEST")
	assert.Error(t, err)
}
