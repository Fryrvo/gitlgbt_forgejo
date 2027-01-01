import {createApp} from 'vue';
import {filterRepoFilesWeighted} from '../features/repo-findfile.js';

export async function initRepoFileSearch() {
  const el = document.querySelector('.repo-file-search-container');
  if (!el) return;

  const {default: RepoFileSearch} = await import(/* webpackChunkName: "repo-file-search" */'../components/GitlgbtRepoFileSearch.vue');
  createApp(RepoFileSearch, {
    repoLink: el.getAttribute('data-repo-link'),
    currentRefNameSubURL: el.getAttribute('data-current-ref-name-sub-url'),
    treeListUrl: el.getAttribute('data-tree-list-url'),
    noResultsText: el.getAttribute('data-no-results-text'),
    placeholder: el.getAttribute('data-placeholder'),
    filterFiles: filterRepoFilesWeighted,
  }).mount(el);
}
