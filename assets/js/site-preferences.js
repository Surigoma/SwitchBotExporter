(() => {
  const storageKey = 'switchbot-exporter-theme';
  const systemTheme = window.matchMedia('(prefers-color-scheme: dark)');
  let preference = 'system';

  try {
    const saved = localStorage.getItem(storageKey);
    if (saved === 'light' || saved === 'dark') {
      preference = saved;
    }
  } catch {
    // The selection still works for this page when storage is unavailable.
  }

  function applyTheme() {
    const theme = preference === 'system'
      ? (systemTheme.matches ? 'dark' : 'light')
      : preference;
    const stylesheet = theme === 'dark' ? 'dark' : 'default';
    if (jtd.getTheme() !== stylesheet) {
      jtd.setTheme(stylesheet);
    }
    document.documentElement.style.colorScheme = theme;
  }

  applyTheme();
  systemTheme.addEventListener('change', applyTheme);

  jtd.onReady(() => {
    const select = document.getElementById('site-theme');
    select.value = preference;
    select.closest('label').hidden = false;
    select.addEventListener('change', () => {
      preference = select.value;
      applyTheme();

      try {
        if (preference === 'system') {
          localStorage.removeItem(storageKey);
        } else {
          localStorage.setItem(storageKey, preference);
        }
      } catch {
        // Keep the current page's selection.
      }
    });
  });
})();
