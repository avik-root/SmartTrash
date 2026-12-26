// A small, dependency-free syntax highlighter for the languages the docs use.
// It escapes its input first, so the result is safe to insert as HTML.

export type Lang = 'sh' | 'powershell' | 'toml' | 'json' | 'text' | string;

export const LANG_LABEL: Record<string, string> = {
  sh: 'Shell', powershell: 'PowerShell', toml: 'TOML', json: 'JSON', text: 'Output',
};

const escCode = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

function commentIndex(line: string): number {
  let q: string | null = null;
  for (let i = 0; i < line.length; i++) {
    const c = line[i];
    if (q) { if (c === q) q = null; continue; }
    if (c === '"' || c === "'") { q = c; continue; }
    if (c === '#' && (i === 0 || /\s/.test(line[i - 1]))) return i;
  }
  return -1;
}

export function highlight(lang: Lang, raw: string): string {
  const lines = escCode(raw).split('\n');
  if (lang === 'json') {
    return lines.map((l) => l.replace(/("(?:[^"\\]|\\.)*")(\s*:)?|\b(-?\d+(?:\.\d+)?|true|false|null)\b/g,
      (_m, s, colon, lit) => (s ? (colon ? `<span class="t-k">${s}</span>${colon}` : `<span class="t-s">${s}</span>`) : `<span class="t-n">${lit}</span>`))).join('\n');
  }
  if (!['sh', 'powershell', 'toml'].includes(lang)) return lines.join('\n');
  return lines.map((line) => {
    let code = line;
    let comment = '';
    const ci = commentIndex(line);
    if (ci >= 0) { code = line.slice(0, ci); comment = `<span class="t-c">${line.slice(ci)}</span>`; }
    if (lang === 'toml') {
      code = code.replace(/^(\s*)(\[\[?[^\]]+\]\]?)|^(\s*)([\w.-]+)(?=\s*=)|("[^"]*"|'[^']*')|\b(true|false|\d+)\b/g,
        (_m, sp1, sec, sp2, key, str, lit) => (sec ? `${sp1}<span class="t-k">${sec}</span>`
          : key ? `${sp2}<span class="t-k">${key}</span>` : str ? `<span class="t-s">${str}</span>` : `<span class="t-n">${lit}</span>`));
      return code + comment;
    }
    const tok = (s: string) => s.replace(/("[^"]*"|'[^']*')|((?:^|\s)--?[A-Za-z][\w-]*)|(\$\{[^}]+\}|\$env:[A-Za-z_]\w*|\$[A-Za-z_][\w]*|%[A-Z_]+%)/g,
      (_m, str, flag, v) => (str ? `<span class="t-s">${str}</span>` : flag ? flag.replace(/(--?[A-Za-z][\w-]*)/, '<span class="t-f">$1</span>') : `<span class="t-v">${v}</span>`));
    const m = code.match(/^(\s*)([A-Za-z][\w.-]*)([\s\S]*)$/);
    code = m ? `${m[1]}<span class="t-x">${m[2]}</span>${tok(m[3])}` : tok(code);
    return code + comment;
  }).join('\n');
}

/** The markup the docs use for a code block; the page wires up the copy button. */
export function codeBlockHTML(lang: Lang, code: string): string {
  const body = code.replace(/^\n+/, '').replace(/\s+$/, '');
  return `<div class="code" data-lang="${lang}"><div class="code-head"><span class="code-lang">${LANG_LABEL[lang] || lang}</span>`
    + '<button class="copy" type="button" aria-label="Copy to clipboard"><span>Copy</span></button></div>'
    + `<pre><code>${highlight(lang, body)}</code></pre></div>`;
}
