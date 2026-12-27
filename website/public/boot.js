// Runs before the page paints. It is a tiny blocking file because the CSP
// allows no inline script. It sets four attributes on <html>:
//   data-theme, data-theme-pref: the colour theme shown (light or dark) and the
//     reader's choice (system, light or dark). src/theme.ts takes over after.
//   data-os, data-os-src: the reader's operating system, so commands for it
//     show from the first frame (a saved choice wins over detection).
//     src/os.tsx keeps it in step afterwards.
(function () {
  var d = document.documentElement, w = window;

  var theme = null;
  try { theme = localStorage.getItem('smarttrash-theme'); } catch (e) { /* storage blocked */ }
  var pref = theme === 'light' || theme === 'dark' ? theme : 'system';
  var light = pref === 'light' || (pref === 'system' && !!w.matchMedia && w.matchMedia('(prefers-color-scheme: light)').matches);
  d.setAttribute('data-theme', light ? 'light' : 'dark');
  d.setAttribute('data-theme-pref', pref);
  // The theme-color tags follow the system setting through their media
  // queries; a chosen theme overrides both once they are parsed.
  if (pref !== 'system') {
    document.addEventListener('DOMContentLoaded', function () {
      var tags = document.querySelectorAll('meta[name="theme-color"]');
      for (var i = 0; i < tags.length; i++) tags[i].setAttribute('content', light ? '#f3f4f8' : '#07080b');
    });
  }

  var os = null, src = 'detected';
  try { os = localStorage.getItem('smarttrash-os'); } catch (e) { /* storage blocked */ }
  if (os === 'macos' || os === 'linux' || os === 'windows') {
    src = 'saved';
  } else {
    // The user agent names the OS family in every major browser; the platform
    // fields are only a fallback, as some browsers report the host's there.
    var n = navigator;
    var pick = function (s) {
      return /win(dows|32|64)|wow64/i.test(s) ? 'windows'
        : /mac|iphone|ipad|ipod/i.test(s) ? 'macos'
        : /linux|x11|cros|android|bsd/i.test(s) ? 'linux'
        : null;
    };
    os = pick(n.userAgent || '') || pick((n.userAgentData && n.userAgentData.platform) || n.platform || '') || 'macos';
  }
  d.setAttribute('data-os', os);
  d.setAttribute('data-os-src', src);
})();
