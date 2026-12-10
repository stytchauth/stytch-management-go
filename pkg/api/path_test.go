package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stytchauth/stytch-management-go/v3/pkg/api"
	"github.com/stytchauth/stytch-management-go/v3/pkg/models/secrets"
	"github.com/stytchauth/stytch-management-go/v3/pkg/stytcherror"
)

func newOfflineClient(t *testing.T) (*api.API, *[]string) {
	t.Helper()
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.EscapedPath())
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	return api.NewClient("workspace-key-test", "secret", api.WithBaseURI(srv.URL), api.WithHTTPClient(srv.Client())), &paths
}

func TestPathParams_AreEscaped(t *testing.T) {
	client, paths := newOfflineClient(t)

	_, err := client.Secrets.Get(context.Background(), secrets.GetRequest{
		ProjectSlug:     "project-test",
		EnvironmentSlug: "test",
		SecretID:        `secret a"b'c<d>e%f`,
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"/pwa/v3/projects/project-test/environments/test/secrets/secret%20a%22b%27c%3Cd%3Ee%25f"}, *paths)
}

func TestPathParams_RejectsValuesThatChangeTheRoute(t *testing.T) {
	client, paths := newOfflineClient(t)

	for _, id := range []string{"..", ".", "a/b", "a/../b", "%2e%2e", "a?b", "a#b", `a\b`} {
		_, err := client.Secrets.Delete(context.Background(), secrets.DeleteRequest{
			ProjectSlug:     "project-test",
			EnvironmentSlug: "test",
			SecretID:        id,
		})
		assert.ErrorIs(t, err, stytcherror.ErrInvalidRequestPath, id)

		_, err = client.Secrets.Get(context.Background(), secrets.GetRequest{
			ProjectSlug:     id,
			EnvironmentSlug: "test",
			SecretID:        "secret-test",
		})
		assert.ErrorIs(t, err, stytcherror.ErrInvalidRequestPath, id)
	}
	assert.Empty(t, *paths)
}
