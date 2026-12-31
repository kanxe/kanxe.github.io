// Shared by the two independently generated example pages.
if (window.parent !== window && new URLSearchParams(location.search).get('kanxe') === 'inline') {
  const root = document.documentElement;
  root.classList.add('embedded');
  let host;
  const reportHeight = () => {
    if (host && document.body) {
      window.parent.postMessage({ type:'kanxe:height', height:document.body.getBoundingClientRect().height }, host);
    }
  };
  window.addEventListener('message', ({source, origin, data}) => {
    if (source !== window.parent || data?.type !== 'kanxe:theme') return;
    host = origin;
    root.dataset.theme = data.theme === 'night' ? 'night' : 'day';
    reportHeight();
  });
  document.addEventListener('DOMContentLoaded', () => {
    new ResizeObserver(reportHeight).observe(document.body);
    reportHeight();
  });
}
