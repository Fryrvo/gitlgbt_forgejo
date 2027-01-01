import {queryElems} from '../utils/dom.ts';
import {createTippy} from '../modules/tippy.js';

function initClonePanelButton(btn) {
  const elPanel = btn.nextElementSibling;
  btn.addEventListener('click', () => {
    createTippy(btn, {
      content: elPanel,
      trigger: 'click',
      placement: 'bottom-end',
      interactive: true,
      hideOnClick: true,
      showOnCreate: true,
    });
  }, {once: true});
}

export function initRepoClonePanel() {
  queryElems('.js-btn-clone-panel', initClonePanelButton);
}
