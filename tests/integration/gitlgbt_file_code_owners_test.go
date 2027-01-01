// Copyright The Gitea Authors. All rights reserved.
// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package integration

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFileCodeOwners(t *testing.T) {
	onApplicationRun(t, func(t *testing.T, u *url.URL) {
		session := loginUser(t, "user2")
		content := "README.md @user5 @org3/team1 @user5\nother/.* @user4\n!.*\\.md @user8\n"
		testNewFileToNewBranch(t, session, "user2", "repo1", "master", "code-owners", "CODEOWNERS", content)

		getOwners := func(t *testing.T, path string) string {
			t.Helper()
			resp := session.MakeRequest(t, NewRequest(t, "GET", "/user2/repo1/"+path), http.StatusOK)
			return NewHTMLParser(t, resp.Body).Find(".file-codeowners a").Text()
		}

		assert.Equal(t, "@user5@org3/team1", getOwners(t, "src/branch/code-owners/README.md"))
		assert.Equal(t, "@user8", getOwners(t, "src/branch/code-owners/CODEOWNERS"))
		assert.Empty(t, getOwners(t, "src/branch/code-owners"))
		assert.Empty(t, getOwners(t, "src/branch/master/README.md"))
	})
}
