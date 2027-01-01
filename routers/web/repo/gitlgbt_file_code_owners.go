// Copyright The Gitea Authors. All rights reserved.
// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package repo

import (
	issues_model "forgejo.org/models/issues"
	org_model "forgejo.org/models/organization"
	"forgejo.org/modules/log"
	"forgejo.org/modules/setting"
	"forgejo.org/modules/util"
	"forgejo.org/services/context"
)

type fileCodeOwner struct {
	CodeOwnerName string
	CodeOwnerLink string
}

func getCodeOwnerRules(ctx *context.Context) []*issues_model.CodeOwnerRule {
	for _, file := range []string{"CODEOWNERS", "docs/CODEOWNERS", ".gitea/CODEOWNERS", ".forgejo/CODEOWNERS"} {
		blob, err := ctx.Repo.Commit.GetBlobByPath(file)
		if err != nil {
			continue
		}
		rc, size, err := blob.NewTruncatedReader(setting.UI.MaxDisplayFileSize)
		if err != nil {
			log.Error("NewTruncatedReader: %v", err)
			continue
		}
		rules, _ := issues_model.GetCodeOwnersFromReader(ctx, rc, size > setting.UI.MaxDisplayFileSize)
		return rules
	}
	return nil
}

func prepareFileCodeOwners(ctx *context.Context) {
	var owners []fileCodeOwner
	seen := make(map[string]bool)
	add := func(name, link string) {
		if !seen[link] {
			owners = append(owners, fileCodeOwner{name, link})
			seen[link] = true
		}
	}
	for _, rule := range getCodeOwnerRules(ctx) {
		if rule.Rule.MatchString(ctx.Repo.TreePath) == rule.Negative {
			continue
		}
		for _, user := range rule.Users {
			add("@"+user.Name, user.HomeLink())
		}
		for _, team := range rule.Teams {
			org, err := org_model.GetOrgByID(ctx, team.OrgID)
			if err != nil {
				continue
			}
			add("@"+org.Name+"/"+team.Name, org.HomeLink()+"/teams/"+util.PathEscapeSegments(team.LowerName))
		}
	}
	ctx.Data["FileCodeOwners"] = owners
}
