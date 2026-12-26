import { AnimatePresence, motion, useMotionValue, useReducedMotion, useScroll } from 'motion/react';
import { Fragment, useEffect, useRef, useState } from 'react';
import { Icon, ItsavikLogo } from '../components/Icons';
import { Code, Counter, EASE_OUT, Item, Magnetic, Reveal, SectionHead, Segmented, Stagger } from '../components/ui';
import { Link } from '../router';
import { OS_LIST, useOs, type OS } from '../os';
import { SITE } from '../site';

// ------------------------------------------------------------ marquee

// A tilted, two-row band of large type: the first row alternates solid and outlined
// words, the second is set in the accent gradient and runs the other way.
const ROW1 = ['node_modules', '.venv', 'target/', 'DerivedData', '__pycache__', '.gradle', 'Pods', '.next', '.dart_tool'];
const ROW2 = ['~/Library/Caches', 'go-build', '~/.npm/_cacache', '~/.cargo/registry', '.terraform', 'zig-cache', '~/.cache/pip', 'old installers'];

function Sparkle() {
  return (
    <svg className="spark" viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path d="M12 0C12.9 6.4 17.6 11.1 24 12 17.6 12.9 12.9 17.6 12 24 11.1 17.6 6.4 12.9 0 12 6.4 11.1 11.1 6.4 12 0Z" />
    </svg>
  );
}

export function Marquee() {
  const ref = useRef<HTMLElement>(null);
  const reduce = useReducedMotion();
  const { scrollYProgress } = useScroll({ target: ref, offset: ['start end', 'end start'] });
  // Scrolling the page also slides the rows, in opposite directions. Both start at 0 so the
  // server render and the first client render agree.
  const x1 = useMotionValue(0);
  const x2 = useMotionValue(0);
  useEffect(() => {
    if (reduce) { x1.set(0); x2.set(0); return; }
    const move = (v: number) => { x1.set((0.5 - v) * 220); x2.set((v - 0.5) * 220); };
    move(scrollYProgress.get());
    return scrollYProgress.on('change', move);
  }, [reduce, scrollYProgress, x1, x2]);

  const words = (items: string[], grad: boolean, copy: boolean) => items.map((t, i) => (
    <Fragment key={`${copy ? 'b' : 'a'}${i}`}>
      <span className={`tk ${grad ? 'tk-grad' : i % 2 ? 'tk-outline' : 'tk-solid'}`} aria-hidden={copy || undefined}>{t}</span>
      <Sparkle />
    </Fragment>
  ));
  return (
    <section className="ticker" ref={ref} aria-label="Examples of what SmartTrash detects" data-anim="">
      <div className="ticker-band">
        <motion.div className="ticker-row" style={{ x: x1 }}>
          <div className="ticker-track">{words(ROW1, false, false)}{words(ROW1, false, true)}</div>
        </motion.div>
        <motion.div className="ticker-row rev" style={{ x: x2 }}>
          <div className="ticker-track">{words(ROW2, true, false)}{words(ROW2, true, true)}</div>
        </motion.div>
      </div>
    </section>
  );
}

// ------------------------------------------------------------ stats

export function Stats() {
  const items: [number, string, string][] = [[120, '+', 'evidence-based detection rules'], [23, '', 'ecosystems and cache categories'], [8, '', 'safety layers checked before each removal'], [0, '', 'network requests, trackers or accounts']];
  return (
    <div className="wrap">
      <Stagger className="stats" stagger={0.1}>
        {items.map(([n, suf, label]) => (
          <Item key={label} className="stat"><b className="silver"><Counter to={n} suffix={suf} /></b><span>{label}</span></Item>
        ))}
      </Stagger>
    </div>
  );
}

// ------------------------------------------------------------ compare

type V = 'yes' | 'no' | 'part';
const ROWS: [string, V, V, V][] = [
  ['Confirms every single removal', 'yes', 'no', 'part'], ['Moves to the Trash with undo', 'yes', 'no', 'part'],
  ['Knows project markers such as package.json', 'yes', 'no', 'no'], ['Never offers git-tracked files', 'yes', 'no', 'no'],
  ['Compiled-in OS protections', 'yes', 'no', 'part'], ['Re-checks each path right before removal', 'yes', 'no', 'no'],
  ['Works offline, no telemetry, free', 'yes', 'yes', 'part'],
];
function Mark({ v }: { v: V }) {
  const label = v === 'yes' ? 'Yes' : v === 'no' ? 'No' : 'Partly';
  return (
    <span className={`mk ${v}`} role="img" aria-label={label}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.8" strokeLinecap="round" strokeLinejoin="round">
        <motion.path d={v === 'yes' ? 'm5 12.5 4.5 4.5L19 7.5' : v === 'no' ? 'M7 7l10 10M17 7 7 17' : 'M6 12h12'}
          initial={{ pathLength: 0 }} whileInView={{ pathLength: 1 }} viewport={{ once: true }} transition={{ duration: 0.5, delay: 0.2, ease: EASE_OUT }} />
      </svg>
    </span>
  );
}

export function Compare() {
  return (
    <section className="section" id="compare">
      <div className="wrap">
        <SectionHead eyebrow="Why SmartTrash" title="Built for developer disks."
          lead="Deleting by hand is fast but unforgiving, and generic cleaners do not know what a project is. SmartTrash knows both." />
        <Reveal className="compare-wrap">
          <table className="compare">
            <thead><tr><th scope="col">Capability</th><th scope="col" className="us"><span>SmartTrash</span></th><th scope="col">rm -rf by hand</th><th scope="col">One-click cleaners</th></tr></thead>
            <Stagger as="tbody" stagger={0.06}>
              {ROWS.map(([cap, a, b, c]) => (
                <Item as="tr" key={cap}><th scope="row">{cap}</th><td className="us"><Mark v={a} /></td><td><Mark v={b} /></td><td><Mark v={c} /></td></Item>
              ))}
            </Stagger>
          </table>
        </Reveal>
      </div>
    </section>
  );
}

// ------------------------------------------------------------ install

const INSTALL: Record<OS, { steps: [string, string, string][]; foot: React.ReactNode }> = {
  macos: {
    steps: [
      ['Install Go and Git', 'sh', 'brew install go git     # or the .pkg installer from go.dev/dl'],
      ['Build and install', 'sh', 'git clone https://github.com/avik-root/SmartTrash.git\ncd SmartTrash\nmkdir -p ~/.local/bin\ngo build -o ~/.local/bin/smarttrash ./cmd/smarttrash\necho \'export PATH="$HOME/.local/bin:$PATH"\' >> ~/.zshrc && source ~/.zshrc'],
      ['Run it', 'sh', 'smarttrash          # terminal UI, with setup on first run\nsmarttrash web      # web UI in your browser'],
    ],
    foot: <>Full guide, including Full Disk Access and uninstalling: <Link to="/docs/install-macos">Install on macOS</Link>.</>,
  },
  linux: {
    steps: [
      ['Install Go and Git', 'sh', 'sudo apt install golang-go git      # Debian, Ubuntu\nsudo dnf install golang git         # Fedora\nsudo pacman -S go git               # Arch'],
      ['Build and install', 'sh', 'git clone https://github.com/avik-root/SmartTrash.git\ncd SmartTrash\nmkdir -p ~/.local/bin\nCGO_ENABLED=0 go build -o ~/.local/bin/smarttrash ./cmd/smarttrash'],
      ['Run it', 'sh', 'smarttrash          # terminal UI, with setup on first run\nsmarttrash web      # web UI in your browser'],
    ],
    foot: <>Distribution packages can lag behind; the <Link to="/docs/install-linux">Linux guide</Link> covers the official tarball, PATH setup, SSH and WSL.</>,
  },
  windows: {
    steps: [
      ['Install Go and Git', 'powershell', 'winget install --id GoLang.Go -e\nwinget install --id Git.Git -e'],
      ['Build and install', 'powershell', 'git clone https://github.com/avik-root/SmartTrash.git\ncd SmartTrash\n$bin = "$env:LOCALAPPDATA\\Programs\\smarttrash"\nNew-Item -ItemType Directory -Force -Path $bin | Out-Null\ngo build -o "$bin\\smarttrash.exe" .\\cmd\\smarttrash\n[Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path", "User") + ";$bin", "User")'],
      ['Reopen the terminal and run it', 'powershell', 'smarttrash          # terminal UI, with setup on first run\nsmarttrash web      # web UI in your browser'],
    ],
    foot: <>Use a normal, non-administrator terminal. The <Link to="/docs/install-windows">Windows guide</Link> covers the MSI installer, the Recycle Bin and uninstalling.</>,
  },
};

export function Install() {
  const { os, setOs } = useOs();
  const cur = INSTALL[os];
  return (
    <section className="section" id="install">
      <div className="wrap">
        <SectionHead eyebrow="Install" title="Up and running in two minutes."
          lead="SmartTrash builds from source with Go into a single binary with no runtime dependencies. Pick your system." />
        <Reveal className="card install-card">
          <div className="install-top"><Segmented label="Operating system" items={OS_LIST} value={os} onChange={setOs} /></div>
          <AnimatePresence mode="wait" initial={false}>
            <motion.div key={os} initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -8 }} transition={{ duration: 0.25, ease: EASE_OUT }}>
              <ol className="install-steps">
                {cur.steps.map(([title, lang, code], i) => (
                  <motion.li key={title} initial={{ opacity: 0, x: -10 }} animate={{ opacity: 1, x: 0 }} transition={{ delay: 0.08 * i, duration: 0.4, ease: EASE_OUT }}>
                    <span className="is-n">{i + 1}</span>
                    <div><h4>{title}</h4><Code code={code} lang={lang} /></div>
                  </motion.li>
                ))}
              </ol>
              <p className="install-foot">{cur.foot}</p>
            </motion.div>
          </AnimatePresence>
        </Reveal>
      </div>
    </section>
  );
}

// ------------------------------------------------------------ FAQ

const FAQ: [string, React.ReactNode][] = [
  ['Does SmartTrash ever delete something without asking?', <>No. Every removal is confirmed, in the terminal UI, the web UI and the CLI. Commands that can delete refuse to run without an interactive terminal, so a script can never remove anything by accident. Read-only commands such as <code>scan</code> and <code>clean --dry-run</code> work anywhere.</>],
  ['Can I get my files back?', <>Yes. By default, items go to the system Trash (macOS and Linux) or the Recycle Bin (Windows). On macOS and Linux, <code>smarttrash undo</code> restores a whole session to the original paths. On Windows, restore items from the Recycle Bin in Explorer.</>],
  ['Will cleaning break my projects?', <>Everything SmartTrash offers can be regenerated, and each item shows the command that rebuilds it, such as <code>npm install</code> or <code>cargo build</code>. Items that need a reinstall are rated moderate and are not preselected in projects you used recently. Items that are expensive to recreate are rated caution and are never preselected.</>],
  ['Why does it refuse to run with sudo or as Administrator?', <>It never needs elevation, and running as root would widen what a mistake could damage. For system-owned space, such as package manager caches or the systemd journal, SmartTrash shows the command for you to run yourself.</>],
  ['Does SmartTrash send any data anywhere?', <>No. It makes no network requests, has no telemetry and needs no account. The web UI runs on <code>127.0.0.1</code>, with every asset embedded in the binary.</>],
  ['Why does the web UI ask for my password?', <>So that nobody else who can reach your browser or your loopback port can see your files or clean them. It is the password of your computer account; the operating system checks it and SmartTrash never stores it. On a single-user machine you can start it with <code>smarttrash web --no-login</code>; high-risk items still need the three checks.</>],
  ['How do I stop SmartTrash from touching a folder?', <>Put a <code>.smarttrashkeep</code> file in it, run <code>smarttrash protect add PATH</code>, or add the path to <code>scope.exclude</code> in the config. Built-in protections always apply, whatever the configuration says.</>],
];

function FaqItem({ q, a, i }: { q: string; a: React.ReactNode; i: number }) {
  const [open, setOpen] = useState(i === 0);
  const id = `faq-${i}`;
  return (
    <Item className={`faq-item ${open ? 'open' : ''}`}>
      <h3>
        <button type="button" aria-expanded={open} aria-controls={id} onClick={() => setOpen((v) => !v)}>
          <span>{q}</span><span className="faq-ic" aria-hidden="true"><i /><i /></span>
        </button>
      </h3>
      <AnimatePresence initial={false}>
        {open && (
          <motion.div id={id} className="faq-a" initial={{ height: 0, opacity: 0 }} animate={{ height: 'auto', opacity: 1 }} exit={{ height: 0, opacity: 0 }}
            transition={{ duration: 0.32, ease: EASE_OUT }}>
            <div>{a}</div>
          </motion.div>
        )}
      </AnimatePresence>
    </Item>
  );
}

export function Faq() {
  return (
    <section className="section" id="faq">
      <div className="wrap">
        <SectionHead eyebrow="FAQ" title="Questions, answered." />
        <Stagger className="faq" stagger={0.05}>{FAQ.map(([q, a], i) => <FaqItem key={q} q={q} a={a} i={i} />)}</Stagger>
      </div>
    </section>
  );
}

// ------------------------------------------------------------ developer

export function Developer() {
  return (
    <section className="section" id="developer">
      <div className="wrap">
        <Reveal className="dev-card">
          <div className="dev-border" aria-hidden="true" data-anim="" />
          <div className="dev-mark" aria-hidden="true" data-anim=""><ItsavikLogo className="dev-logo" size={96} /><i /><i /><i /></div>
          <div className="dev-copy">
            <span className="eyebrow"><i />The developer</span>
            <h2>Built by <span className="grad-text">{SITE.author}</span></h2>
            <p>SmartTrash is designed and developed by {SITE.author} as a free, open-source project: the rules engine, the safety guard, the terminal UI, the web UI and this website. Bug reports, ideas and pull requests are welcome.</p>
          </div>
          <div className="dev-links">
            <Magnetic><a className="btn btn-primary" href={SITE.authorUrl} target="_blank" rel="noopener noreferrer"><Icon name="globe" size={16} />{SITE.authorHost}</a></Magnetic>
            <a className="btn btn-ghost" href={SITE.repo} target="_blank" rel="noopener noreferrer"><Icon name="github" size={16} />Repository</a>
            <a className="btn btn-ghost" href={`${SITE.repo}/issues`} target="_blank" rel="noopener noreferrer"><Icon name="alert" size={16} />Report an issue</a>
          </div>
        </Reveal>
      </div>
    </section>
  );
}

// ------------------------------------------------------------ call to action

export function Cta() {
  return (
    <section className="wrap cta">
      <Reveal className="cta-box">
        <div className="cta-bg" aria-hidden="true" data-anim=""><i /><i /></div>
        <h2>Take your disk back,<br /><span className="grad-text">safely.</span></h2>
        <p>Install SmartTrash, run a scan and see how much space your tools are holding on to. Nothing is removed until you say so.</p>
        <div className="hero-cta">
          <Magnetic><Link to="/docs/quick-start" className="btn btn-primary btn-lg">Read the quick start<Icon name="arrow" size={17} /></Link></Magnetic>
          <Magnetic><Link to="/docs" className="btn btn-ghost btn-lg"><Icon name="book" size={17} />Browse the docs</Link></Magnetic>
        </div>
      </Reveal>
    </section>
  );
}
