package internal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stytchauth/stytch-management-go/v3/pkg/api/internal"
	"github.com/stytchauth/stytch-management-go/v3/pkg/stytcherror"
)

func TestValidateRequestPath_RejectsMalformedPaths(t *testing.T) {
	for _, slug := range []string{
		"../x", "..", ".", "a/../b", "%2e%2e", "%2e%2e/x", "%2E", "a%2Fb", "a?b=1", "a#b", `a\b`,
		"%252e%252e/x", "%25252e%25252e/x", "%25%32%65%25%32%65/x", "a%252Fb", "a%5Cb", "a%3Fb", "a%23b",
		"%2525252525252e",
	} {
		path := "/pwa/v3/projects/" + slug + "/environments"
		assert.ErrorIs(t, internal.ValidateRequestPath(path), stytcherror.ErrInvalidRequestPath, path)
	}
}

func TestValidateRequestPath_AllowsNormalPaths(t *testing.T) {
	for _, path := range []string{
		"/pwa/v3/projects",
		"/pwa/v3/projects/project-test-123/environments/test/secrets/secret-test-1",
		"/pwa/v3/projects/a.b",
		"/pwa/v3/projects/a%20b/x.y",
		"/pwa/v3/projects/a%2Bb%40c",
		"/pwa/v3/projects/%25zz",
	} {
		assert.NoError(t, internal.ValidateRequestPath(path), path)
	}
}
