// Download: prebuilt binaries on GitHub Releases.
//
// Every link goes to /releases/latest, which GitHub keeps pointed at the
// newest release, so the site never needs a rebuild to stay current. The page
// does not call the GitHub API: the CSP allows connections only to this site,
// and the privacy page promises no requests to other companies. The terminal
// commands look the version up themselves, on the reader's machine.
import { Icon, Logo, type IconName } from '../components/Icons';
import { Code, Item, Magnetic, Reveal, SectionHead, Spotlight, Stagger } from '../components/ui';
import { Link } from '../router';
import { OS_LIST, OsOnly, OsSwitch, type OS } from '../os';
import { SITE } from '../site';

const LATEST = `${SITE.repo}/releases/latest`;
const ALL = `${SITE.repo}/releases`;
const API = 'https://api.github.com/repos/avik-root/SmartTrash/releases/latest';
const DL = 'https://github.com/avik-root/SmartTrash/releases/download';

const PLATFORMS: { id: OS; label: string; note: string; files: { cpu: string; file: string }[] }[] = [
  { id: 'macos', label: 'macOS', note: 'Apple silicon and Intel', files: [{ cpu: 'Apple silicon', file: 'darwin_arm64.tar.gz' }, { cpu: 'Intel', file: 'darwin_amd64.tar.gz' }] },
  { id: 'linux', label: 'Linux', note: 'Any distribution, static binary', files: [{ cpu: 'x86-64', file: 'linux_amd64.tar.gz' }, { cpu: 'ARM64', file: 'linux_arm64.tar.gz' }] },
  { id: 'windows', label: 'Windows', note: 'Windows 10 and 11', files: [{ cpu: 'x86-64', file: 'windows_amd64.zip' }, { cpu: 'ARM64', file: 'windows_arm64.zip' }] },
];

// Plain strings, not template literals: the shell needs its own ${...}.
const UNIX_FETCH = [
  'VERSION=$(curl -fsSL ' + API + ' | sed -n \'s/.*"tag_name": *"v\\([^"]*\\)".*/\\1/p\')',
  'OS=$(uname -s | tr \'[:upper:]\' \'[:lower:]\')',
  'ARCH=$(uname -m); case "$ARCH" in x86_64) ARCH=amd64 ;; aarch64) ARCH=arm64 ;; esac',
  'curl -fL "' + DL + '/v$VERSION/smarttrash_${VERSION}_${OS}_${ARCH}.tar.gz" | tar -xzf - smarttrash',
  'mkdir -p ~/.local/bin && mv smarttrash ~/.local/bin/',
];

const TERMINAL: Record<OS, { lang: string; code: string }> = {
  macos: { lang: 'sh', code: [...UNIX_FETCH, 'echo \'export PATH="$HOME/.local/bin:$PATH"\' >> ~/.zshrc && source ~/.zshrc', 'smarttrash version'].join('\n') },
  linux: { lang: 'sh', code: [...UNIX_FETCH, '~/.local/bin/smarttrash version    # add ~/.local/bin to PATH if needed'].join('\n') },
  windows: {
    lang: 'powershell',
    code: [
      '$v = (Invoke-RestMethod ' + API + ').tag_name.TrimStart(\'v\')',
      '$arch = if ($env:PROCESSOR_ARCHITECTURE -eq \'ARM64\') { \'arm64\' } else { \'amd64\' }',
      '$bin = "$env:LOCALAPPDATA\\Programs\\smarttrash"; $zip = "$env:TEMP\\smarttrash.zip"',
      'Invoke-WebRequest "' + DL + '/v$v/smarttrash_${v}_windows_$arch.zip" -OutFile $zip',
      'Expand-Archive $zip -DestinationPath $bin -Force; Unblock-File "$bin\\smarttrash.exe"',
      '$p = [Environment]::GetEnvironmentVariable("Path", "User")',
      'if (($p -split \';\') -notcontains $bin) { [Environment]::SetEnvironmentVariable("Path", "$p;$bin", "User") }',
      '# reopen the terminal, then: smarttrash version',
    ].join('\n'),
  },
};

const FACTS: { icon: IconName; text: string }[] = [
  { icon: 'file', text: 'One binary, no installer' },
  { icon: 'layers', text: 'No runtime dependencies' },
  { icon: 'shield', text: 'SHA-256 checksums' },
  { icon: 'code', text: 'Free, MIT licensed' },
];

const ext = { target: '_blank', rel: 'noopener noreferrer' } as const;

export function Download() {
  return (
    <section className="section" id="download">
      <div className="wrap">
        <SectionHead eyebrow="Download" title="Download the latest release."
          lead="Prebuilt binaries for macOS, Linux and Windows, on Intel and ARM, are published on GitHub Releases. Download one, put it on your PATH and run it." />

        <Reveal className="card dl-card">
          <div className="dl-top">
            <div className="dl-pitch">
              <div className="dl-app">
                <span className="dl-tile" aria-hidden="true"><Logo size={34} /></span>
                <div>
                  <b>SmartTrash</b>
                  <span className="dl-live"><i aria-hidden="true" />Latest release on GitHub</span>
                </div>
              </div>
              {OS_LIST.map(({ id, label }) => (
                <OsOnly key={id} os={id} block>
                  <h3 className="dl-for">For {label}<span>{PLATFORMS.find((p) => p.id === id)!.note}</span></h3>
                </OsOnly>
              ))}
              <div className="dl-actions">
                <Magnetic>
                  <a className="btn btn-primary btn-lg dl-btn" href={LATEST} {...ext}>
                    <Icon name="download" size={18} className="ic-dl" />
                    <span>Download for {OS_LIST.map(({ id, label }) => <OsOnly key={id} os={id}>{label}</OsOnly>)}</span>
                  </a>
                </Magnetic>
                <a className="btn btn-ghost btn-lg" href={ALL} {...ext}><Icon name="package" size={17} />All releases</a>
              </div>
              <ul className="dl-facts">
                {FACTS.map((f) => <li key={f.text}><Icon name={f.icon} size={15} />{f.text}</li>)}
              </ul>
            </div>

            <div className="dl-term">
              <div className="dl-term-head">
                <span><Icon name="terminal" size={15} />Or install from the terminal</span>
                <OsSwitch className="seg-sm" note={false} />
              </div>
              {OS_LIST.map(({ id }) => (
                <OsOnly key={id} os={id} block><Code code={TERMINAL[id].code} lang={TERMINAL[id].lang} /></OsOnly>
              ))}
              <p className="dl-term-note">The command looks up the newest version, downloads the archive for your CPU and installs the binary for your user only, without administrator rights.</p>
            </div>
          </div>

          <Stagger className="dl-grid" stagger={0.07}>
            {PLATFORMS.map((p) => (
              <Item key={p.id}>
                <Spotlight className="dl-os">
                  <div className="dl-os-head" data-os-card={p.id}>
                    <h4>{p.label}</h4>
                    <span className="dl-you">Your system</span>
                  </div>
                  <ul>
                    {p.files.map((f) => (
                      <li key={f.file}>
                        <a href={LATEST} {...ext} aria-label={`Download SmartTrash for ${p.label}, ${f.cpu}, from GitHub Releases`}>
                          <span className="dl-cpu">{f.cpu}</span>
                          <code><span className="dl-ver">smarttrash_…_</span>{f.file}</code>
                          <Icon name="download" size={16} className="ic-dl" />
                        </a>
                      </li>
                    ))}
                  </ul>
                </Spotlight>
              </Item>
            ))}
          </Stagger>

          <div className="dl-foot">
            <p>
              <Icon name="shield" size={15} />
              <span>
                Each release lists a <code>checksums.txt</code> file to check your download against.{' '}
                <OsOnly os="macos">A binary downloaded in a browser is quarantined by macOS; clear it with <code>xattr -d com.apple.quarantine ~/.local/bin/smarttrash</code>.</OsOnly>
                <OsOnly os="linux">Linux builds are static, so they run on any distribution with <code>/etc/os-release</code>.</OsOnly>
                <OsOnly os="windows">Run <code>Unblock-File</code> on a downloaded <code>smarttrash.exe</code> so SmartScreen does not stop it.</OsOnly>
              </span>
            </p>
            <p>Prefer to build it yourself? <Link to="/#install">Build from source with Go</Link>.</p>
          </div>
        </Reveal>
      </div>
    </section>
  );
}
