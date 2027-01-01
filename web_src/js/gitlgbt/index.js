// Copyright 2026 The Codefloe Authors. All rights reserved.
// Copyright 2026 The Fryrvo and Gitlgbt Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

import {initAnnouncement} from './announcement.js';
import {initAnnouncementEditors} from './announcement-editor.js';
import {initBioEditors} from './bio-editor.js';
import {initRepoClonePanel} from './repo-clone.js';
import {initRepoFileSearch} from './repo-file-search.js';
import {initTocPopup} from './toc.js';

function init() {
  initAnnouncement();
  initAnnouncementEditors();
  initBioEditors();
  initRepoClonePanel();
  initRepoFileSearch();
  initTocPopup();
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', init, {once: true});
} else {
  init();
}
