// Copyright The Gitea Authors. All rights reserved.
// Copyright 2026 The Gitlgbt Authors
// Copyright 2026 Fryrvo
// SPDX-License-Identifier: MIT

package repo

import (
	repo_model "forgejo.org/models/repo"
	unit_model "forgejo.org/models/unit"
	"forgejo.org/modules/git"
	"forgejo.org/services/context"
)

func prepareGitlgbtHome(ctx *context.Context, entry *git.TreeEntry) {
	if !entry.IsDir() && !entry.IsSubmodule() {
		prepareFileCodeOwners(ctx)
	}
	prepareHomeSidebarLatestRelease(ctx)
}

func prepareHomeSidebarLatestRelease(ctx *context.Context) {
	if ctx.Repo.TreePath != "" || !ctx.Repo.CanRead(unit_model.TypeReleases) {
		return
	}

	release, err := repo_model.GetLatestReleaseByRepoID(ctx, ctx.Repo.Repository.ID)
	if err != nil && !repo_model.IsErrReleaseNotExist(err) {
		ctx.ServerError("GetLatestReleaseByRepoID", err)
		return
	}

	if release != nil {
		if err = release.LoadAttributes(ctx); err != nil {
			ctx.ServerError("release.LoadAttributes", err)
			return
		}
		ctx.Data["LatestRelease"] = release
	}
}
