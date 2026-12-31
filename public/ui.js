const root = document.documentElement;
const theme = document.querySelector('#theme');
function applyTheme(mode) {
  root.dataset.theme = mode;
  theme.setAttribute('aria-label', mode === 'night' ? '切换到浅色模式' : '切换到深色模式');
}
applyTheme(root.dataset.theme);
theme.onclick = () => {
  applyTheme(root.dataset.theme === 'night' ? 'day' : 'night');
  try { localStorage.setItem('kanxe-theme', root.dataset.theme); } catch {}
};

const dialog = document.querySelector('dialog');
const input = dialog.querySelector('input');
const results = dialog.querySelector('#results');
function search() {
  const query = input.value.trim().toLowerCase();
  let found = false;
  for (const item of results.querySelectorAll('a')) {
    item.hidden = !(item.textContent + item.dataset.info).toLowerCase().includes(query);
    if (!item.hidden) found = true;
  }
  results.querySelector('p').hidden = found;
}
function openSearch() {
  input.value = '';
  search();
  dialog.showModal();
  input.focus();
}
input.oninput = search;
document.querySelector('#search').onclick = openSearch;
dialog.querySelector('button').onclick = () => dialog.close();
dialog.onclick = event => {
  if (event.target === dialog && !dialog.querySelector('div').contains(event.target)) {
    const rect = dialog.getBoundingClientRect();
    if (event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom) dialog.close();
  }
};
document.addEventListener('keydown', event => {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault();
    openSearch();
  }
});

const tags = document.querySelectorAll('[data-tag]');
for (const button of tags) {
  button.onclick = () => {
    for (const tag of tags) tag.setAttribute('aria-pressed', tag === button);
    for (const entry of document.querySelectorAll('.entry')) {
      const selected = button.dataset.tag;
      entry.hidden = selected && !JSON.parse(entry.dataset.tags).includes(selected);
    }
  };
}

function syncFrame(frame) {
  frame.contentWindow?.postMessage({
    type: 'kanxe:theme',
    theme: root.dataset.theme
  }, new URL(frame.src).origin);
}

document.addEventListener('load', event => {
  if (event.target.matches?.('.research-view iframe')) syncFrame(event.target);
}, true);

window.addEventListener('message', ({source, origin, data}) => {
  if (data?.type !== 'kanxe:height' || !Number.isFinite(data.height)) return;
  for (const frame of document.querySelectorAll('.research-view iframe')) {
    if (source !== frame.contentWindow || origin !== new URL(frame.src).origin) continue;
    if (data.height > 0) frame.style.height = Math.min(4096, Math.ceil(data.height)) + 'px';
  }
});

new MutationObserver(() => {
  document.querySelectorAll('.research-view iframe').forEach(syncFrame);
}).observe(root, {attributes:true, attributeFilter:['data-theme']});
document.querySelectorAll('.research-view iframe').forEach(syncFrame);

for (const avatar of document.querySelectorAll('img[data-fallback]')) {
  const fallback = () => {
    avatar.classList.add('generated');
    avatar.src = avatar.dataset.fallback;
  };
  if (avatar.complete && !avatar.naturalWidth) fallback();
  else avatar.addEventListener('error', fallback, {once:true});
}
