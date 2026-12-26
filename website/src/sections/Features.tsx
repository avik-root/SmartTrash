import { motion } from 'motion/react';
import { Icon, type IconName } from '../components/Icons';
import { EASE_OUT, SectionHead, Spotlight } from '../components/ui';

const TAGS = ['JavaScript', 'Python', 'Go', 'Rust', 'JVM', '.NET', 'Swift', 'Flutter', 'Ruby', 'PHP', 'Elixir', 'Haskell', 'Zig', 'C/C++', 'Terraform', 'Unity'];

function Card({ icon, title, children, art, className = '', i = 0 }: { icon: IconName; title: string; children: React.ReactNode; art?: React.ReactNode; className?: string; i?: number }) {
  return (
    <motion.div className={`bento-cell ${className}`} data-reveal="" initial={{ opacity: 0, y: 24, scale: 0.98 }} whileInView={{ opacity: 1, y: 0, scale: 1 }}
      viewport={{ once: true, margin: '0px 0px -8% 0px' }} transition={{ duration: 0.6, delay: (i % 3) * 0.08, ease: EASE_OUT }}>
      <Spotlight as="article" className="card bento-card">
        {art && <div className="art" aria-hidden="true" data-anim="">{art}</div>}
        <div className="card-copy">
          <span className="f-icon"><Icon name={icon} size={20} /></span>
          <h3>{title}</h3>
          <div className="card-text">{children}</div>
        </div>
      </Spotlight>
    </motion.div>
  );
}

const EvidenceArt = () => (
  <div className="art-evidence">
    <div className="tree">
      <div className="tr"><Icon name="folder" size={15} /><b>shop-api/</b></div>
      <div className="tr l1 marker"><Icon name="file" size={14} />package.json<span className="tag ok">marker</span></div>
      <div className="tr l1 match"><Icon name="folder" size={14} />node_modules/<span className="tag acc">matched · 1.9 GB</span></div>
      <div className="tr l1 dim"><Icon name="folder" size={14} />src/<span className="tag">tracked, skipped</span></div>
    </div>
    <svg className="link" viewBox="0 0 60 60" preserveAspectRatio="none"><path d="M6 14 C 40 14, 40 38, 6 38" /></svg>
  </div>
);

const AskArt = () => (
  <div className="art-ask">
    <div className="q">Remove <b>dist</b> <span>(310 MB)</span>?</div>
    <div className="keys"><kbd className="k-y">y</kbd><kbd className="k-n">n</kbd><kbd>a</kbd><kbd>q</kbd></div>
  </div>
);

const UndoArt = () => (
  <div className="art-undo">
    <span className="chip-file"><Icon name="folder" size={13} />.next</span>
    <span className="bin"><Icon name="trash" size={26} /></span>
  </div>
);

const RadarArt = () => (
  <div className="art-radar"><div className="sweep" /><i className="b1" /><i className="b2" /><i className="b3" /><div className="rings" /></div>
);

const ProtectArt = () => (
  <ul className="art-protect">
    {['/System', '~/.ssh', 'C:\\Windows', '~/Documents'].map((p, i) => (
      <li key={p} style={{ '--i': i } as React.CSSProperties}><span>{p}</span><Icon name="lock" size={13} /></li>
    ))}
  </ul>
);

const EngineArt = () => (
  <div className="art-engine">
    <svg viewBox="0 0 300 120" preserveAspectRatio="xMidYMid meet">
      <path className="wire" d="M50 60 H120" /><path className="wire" d="M180 60 H250" /><path className="wire" d="M150 30 V8" />
      <path className="pulse" d="M50 60 H120" /><path className="pulse p2" d="M180 60 H250" />
    </svg>
    <span className="node n1"><Icon name="terminal" size={16} />TUI</span>
    <span className="node core"><Icon name="cpu" size={18} />engine</span>
    <span className="node n2"><Icon name="globe" size={16} />Web</span>
    <span className="node n3"><Icon name="code" size={14} />CLI · JSON</span>
  </div>
);

const GitArt = () => (
  <div className="art-git">
    <svg viewBox="0 0 160 70"><path className="br" d="M14 50 H146" /><path className="br alt" d="M50 50 C 64 50, 64 20, 80 20 H120 C 134 20, 134 50, 146 50" />
      {[14, 50, 96, 146].map((x) => <circle key={x} cx={x} cy={50} r={5} />)}<circle cx={100} cy={20} r={5} className="alt" /></svg>
    <div className="files"><span className="ok"><Icon name="lock" size={12} />src/ tracked</span><span className="acc"><Icon name="check" size={12} />dist/ ignored</span></div>
  </div>
);

const PassArt = () => (
  <div className="art-pass">
    <div className="field"><Icon name="lock" size={14} /><span className="dots">{Array.from({ length: 8 }, (_, i) => <i key={i} style={{ '--i': i } as React.CSSProperties} />)}</span></div>
    <span className="ok-badge"><Icon name="check" size={13} />verified by the OS</span>
  </div>
);

const OfflineArt = () => (
  <div className="art-offline"><span className="pulse-ring" /><span className="pulse-ring r2" /><span className="core"><Icon name="wifiOff" size={22} /></span></div>
);

const FailArt = () => (
  <div className="art-fail">
    <div className="os ok"><Icon name="check" size={13} />macOS 15 · arm64 <b>verified</b></div>
    <div className="os ro"><Icon name="eye" size={13} />unknown system <b>read-only</b></div>
  </div>
);

export function Features() {
  return (
    <section className="section" id="features">
      <div className="wrap">
        <SectionHead eyebrow="Features" title={<>Careful enough to trust,<br />fast enough to use daily.</>}
          lead="SmartTrash treats your disk as something it can damage. It cleans what can be rebuilt and leaves everything else alone." />
        <div className="bento">
          <Card i={0} className="w4" icon="sparkles" title="Evidence, not guesswork" art={<EvidenceArt />}>
            <p>A folder is offered only when a rule matches and the marker files that prove what it is sit next to it. <code>node_modules</code> needs a <code>package.json</code>, <code>target/</code> needs <code>Cargo.toml</code> or <code>pom.xml</code>.</p>
            <div className="feature-tags">{TAGS.map((t) => <span key={t}>{t}</span>)}</div>
          </Card>
          <Card i={1} className="w2" icon="keyboard" title="Asks every time" art={<AskArt />}>
            <p>Each removal is confirmed. Items rated caution are confirmed one at a time, and nothing is deleted in the background.</p>
          </Card>
          <Card i={2} className="w2" icon="undo" title="Undo anything" art={<UndoArt />}>
            <p>Removal goes to the Trash or Recycle Bin, and every session is journaled, so <code>smarttrash undo</code> puts items back.</p>
          </Card>
          <Card i={3} className="w2" icon="radar" title="Deep system scan" art={<RadarArt />}>
            <p>With your one-time permission, it finds OS and app caches, stale temp files, browser caches and the biggest folders on every drive.</p>
          </Card>
          <Card i={4} className="w2" icon="shield" title="Protected by default" art={<ProtectArt />}>
            <p>System folders, keys and cloud drives are protected by tables compiled into the binary. Config can add protections, never remove them.</p>
          </Card>
          <Card i={5} className="w4" icon="layers" title="Three interfaces, one engine" art={<EngineArt />}>
            <p>An animated terminal UI for the keyboard, a local web UI with a treemap of your disk, and a CLI with JSON output for scripts. They share the same rules, guard and history, so they always agree.</p>
          </Card>
          <Card i={6} className="w2" icon="git" title="Git-aware" art={<GitArt />}>
            <p>Generic folders such as <code>build/</code> are checked against git. Tracked files are never offered, and a folder holding a repository is never removed.</p>
          </Card>
          <Card i={7} className="w2" icon="lock" title="Password-locked web UI" art={<PassArt />}>
            <p>The web UI asks for your account password first. High-risk items need your password, their name and a math check.</p>
          </Card>
          <Card i={8} className="w2" icon="wifiOff" title="Offline and private" art={<OfflineArt />}>
            <p>One static binary: no CGO, no network access, no telemetry, no account. The web UI listens on 127.0.0.1 only.</p>
          </Card>
          <Card i={9} className="w2" icon="alert" title="Fails closed" art={<FailArt />}>
            <p>The OS is identified before anything else. If SmartTrash cannot verify the system, it still scans but runs read-only.</p>
          </Card>
        </div>
      </div>
    </section>
  );
}
