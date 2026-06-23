package jira

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPriorities(t *testing.T) {
	var unexpectedStatusCode bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/rest/api/2/priority", r.URL.Path)

		if unexpectedStatusCode {
			w.WriteHeader(http.StatusInternalServerError)
		} else {
			resp, err := os.ReadFile("./testdata/priorities.json")
			assert.NoError(t, err)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(resp)
		}
	}))
	defer server.Close()

	client := NewClient(Config{Server: server.URL}, WithTimeout(3))

	actual, err := client.Priorities()
	assert.NoError(t, err)

	expected := []*Priority{
		{ID: "1", Name: "Highest"},
		{ID: "2", Name: "High"},
		{ID: "3", Name: "Medium"},
		{ID: "4", Name: "Low"},
		{ID: "5", Name: "Lowest"},
	}
	assert.Equal(t, expected, actual)

	unexpectedStatusCode = true
	_, err = client.Priorities()
	assert.Error(t, err)
}
