// Sets <html data-os> before the page paints, so commands for the reader's
// operating system show from the first frame (a saved choice wins over
// detection). It is a tiny blocking file because the CSP allows no inline
// script. src/os.tsx keeps the attribute in step afterwards.
(function () {
  var d = document.documentElement, os = null, src = 'detected';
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
