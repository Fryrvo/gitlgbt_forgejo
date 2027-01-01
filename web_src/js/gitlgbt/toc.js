import {createTippy} from '../modules/tippy.js';
import {toggleElem} from '../utils/dom.ts';

export function initTocPopup() {
  const wrapper = document.querySelector('.toc-popup');
  const actions = document.querySelector('.non-diff-file-content .file-header .file-actions');
  const headings = Array.from(document.querySelectorAll('.file-view.markup :is(h1, h2, h3, h4, h5, h6)[id]')).filter((el) => el.textContent.trim());
  if (!wrapper || !actions || headings.length < 2) return;

  const [btn, popup] = wrapper.children;
  const menu = popup.querySelector('.toc-menu');
  const filter = popup.querySelector('input');
  const items = headings.map((heading) => {
    const item = document.createElement('a');
    item.className = 'item';
    item.setAttribute('role', 'menuitem');
    item.href = `#${encodeURIComponent(heading.id.replace(/^user-content-/, ''))}`;
    item.textContent = heading.textContent.trim();
    item.style.setProperty('--depth', heading.tagName[1]);
    item.addEventListener('click', () => heading.scrollIntoView());
    return item;
  });
  menu.append(...items);
  toggleElem(filter.parentElement, items.length >= 8);
  actions.append(wrapper);
  toggleElem(wrapper, true);

  const tippy = createTippy(btn, {
    content: popup,
    theme: 'menu',
    trigger: 'click',
    interactive: true,
    hideOnClick: true,
    placement: 'bottom-end',
    onShow: () => {
      for (const item of items) item.classList.toggle('active', item.hash === window.location.hash);
    },
    onMount: () => filter.focus({preventScroll: true}),
    onHidden: () => {
      filter.value = '';
      toggleElem(items, true);
    },
  });
  menu.addEventListener('click', () => tippy.hide());
  filter.addEventListener('input', () => {
    for (const item of items) toggleElem(item, item.textContent.toLowerCase().includes(filter.value.toLowerCase()));
    tippy.popperInstance?.update();
  });
}
