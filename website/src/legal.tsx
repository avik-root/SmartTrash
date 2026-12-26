// The Privacy Policy and the Terms and Conditions. Every statement about the
// software matches the code: no network access, local configuration and
// journal, passwords checked by the OS and never stored, loopback-only web UI.
import type { ReactNode } from 'react';
import { Link } from './router';
import { SITE } from './site';
import type { IconName } from './components/Icons';

export type LegalPage = 'privacy' | 'terms';
export interface LegalSection { id: string; title: string; body: ReactNode }
export interface LegalDoc {
  path: string;
  title: string;
  short: string;
  description: string;
  lead: string;
  glance: { icon: IconName; title: string; text: string }[];
  sections: LegalSection[];
}

export const LEGAL_UPDATED = '2026-12-26';
export const LEGAL_UPDATED_LABEL = 'December 26, 2026';

const ext = (href: string, label: ReactNode) => <a href={href} target="_blank" rel="noopener noreferrer">{label}</a>;
const repo = ext(SITE.repo, 'github.com/avik-root/SmartTrash');
const issues = ext(`${SITE.repo}/issues`, 'GitHub issues');
const author = ext(SITE.authorUrl, SITE.authorHost);

export const LEGAL: Record<LegalPage, LegalDoc> = {
  privacy: {
    path: '/privacy',
    title: 'Privacy Policy',
    short: 'Privacy',
    description: 'SmartTrash collects nothing. The app makes no network requests and has no telemetry, and this website uses no cookies, analytics or trackers.',
    lead: 'The short version: the SmartTrash app collects nothing and sends nothing anywhere, and this website uses no cookies, analytics or trackers. The rest of this page explains exactly what is handled, and where.',
    glance: [
      { icon: 'wifiOff', title: 'No telemetry', text: 'The app makes no network requests: no analytics, crash reports or update checks.' },
      { icon: 'drive', title: 'Stays on your machine', text: 'Settings and the clean history are local files that you can read and delete.' },
      { icon: 'key', title: 'Passwords never stored', text: 'Your operating system checks your password. SmartTrash never keeps it.' },
      { icon: 'eye', title: 'No cookies or tracking', text: 'This website has no cookies, analytics, ads or third-party scripts.' },
    ],
    sections: [
      {
        id: 'who-we-are', title: 'Who we are',
        body: <>
          <p>SmartTrash is an open-source disk cleaner designed and developed by <b>{SITE.author}</b> ({author}). The source code is public at {repo}. In this policy, “we” means the SmartTrash project, “the app” means the SmartTrash software, and “the website” means this site.</p>
          <p>The app and the website are both built so that there is very little to disclose. This policy describes what they do in detail, so that you can check it against the source code.</p>
        </>,
      },
      {
        id: 'app', title: 'The SmartTrash app',
        body: <>
          <h3>No data collection</h3>
          <p>The app makes no network requests. It has no telemetry, analytics, crash reporting, advertising, accounts or automatic update checks. Nothing about you, your computer or your files is sent to us or to anyone else.</p>
          <h3>What it reads on your computer</h3>
          <p>To find junk, the app reads the names, sizes and dates of files and folders in the locations you choose to scan, checks for marker files such as <code>package.json</code>, and asks Git whether generic folders are ignored or tracked. It does not read the contents of your documents. Scan results stay in memory on your computer.</p>
          <h3>What it stores, on your computer only</h3>
          <ul>
            <li><b>Configuration.</b> Your settings, in a <code>config.toml</code> file.</li>
            <li><b>Clean history.</b> A journal of each clean session: the paths removed, their sizes, the time, the matching rule and where each item went in the Trash. It makes <code>undo</code> and <code>purge</code> possible. Sessions older than <code>general.history_days</code> (90 days by default) are removed.</li>
          </ul>
          <p>Both live in your user profile: <code>~/Library/Application Support/smarttrash/</code> on macOS, <code>~/.config/smarttrash/</code> and <code>~/.local/state/smarttrash/</code> on Linux, and <code>%APPDATA%\smarttrash\</code> and <code>%LOCALAPPDATA%\smarttrash\</code> on Windows. You can open, edit or delete them at any time. The <Link to="/docs/configuration">configuration docs</Link> describe every setting.</p>
          <h3>Your password</h3>
          <p>The web UI sign-in and the three checks for high-risk items ask for the password of your computer account. SmartTrash passes it to your operating system to verify (Directory Services on macOS, the PAM helper <code>unix_chkpwd</code> on Linux, <code>LogonUser</code> on Windows). The password is never stored, logged or transmitted.</p>
          <h3>The local web UI</h3>
          <p><code>smarttrash web</code> serves its page only on <code>127.0.0.1</code>, your own computer, with every asset built into the app, so the page makes no requests to the internet. Sign-in sessions are random IDs kept only as hashes in memory, and they end when the server stops. In your browser, the page keeps three small values for <code>127.0.0.1</code>: your theme choice and the link token in local storage, and your sign-in session in session storage, which ends when you close the tab.</p>
        </>,
      },
      {
        id: 'website', title: 'This website',
        body: <>
          <h3>No cookies, analytics or trackers</h3>
          <p>The website sets no cookies and runs no analytics, advertising, tracking pixels or third-party scripts. Fonts and all other assets are served from this site, so browsing it makes no requests to other companies.</p>
          <h3>Your operating system choice</h3>
          <p>The website shows install commands for your operating system. It works out your system from information your browser already provides, and only in your browser. When you pick a system yourself, the choice is saved in your browser’s local storage (under <code>smarttrash-os</code>), so commands match on your next visit. It is never sent to us, and you can clear it in your browser settings.</p>
          <h3>Hosting</h3>
          <p>The website is hosted by Vercel. Like any web host, Vercel processes the technical information needed to deliver pages and protect the service, such as your IP address, browser type, the page requested and the time, and may keep it in server logs for a limited period. We do not use this information to identify or profile visitors. Vercel’s handling of it is described in the {ext('https://vercel.com/legal/privacy-policy', 'Vercel Privacy Policy')}.</p>
          <h3>Links to other sites</h3>
          <p>The website links to other sites, such as GitHub, {SITE.authorHost} and go.dev. Their own privacy policies apply when you visit them.</p>
        </>,
      },
      {
        id: 'github', title: 'GitHub',
        body: <p>The source code, issues and discussions are on GitHub. If you open an issue, comment, star the repository or contribute code, GitHub processes that information under the {ext('https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement', 'GitHub General Privacy Statement')}, and what you post there is public. Please do not include personal information, passwords or private file paths in issues.</p>,
      },
      {
        id: 'children', title: 'Children',
        body: <p>SmartTrash and this website are tools for developers and are not directed at children. We do not knowingly collect personal information from anyone, including children under 13.</p>,
      },
      {
        id: 'your-rights', title: 'Your rights',
        body: <>
          <p>Because we do not collect personal information through the app or the website, we generally hold nothing about you to access, correct, export or delete. Everything the app stores is on your own computer, under your control.</p>
          <p>Privacy laws such as the GDPR and the CCPA give you rights over the hosting logs kept by Vercel and over the information you share on GitHub. You can exercise them with those providers, and we will help where we can.</p>
        </>,
      },
      {
        id: 'changes', title: 'Changes to this policy',
        body: <p>If the app or the website changes how information is handled, we will update this page and the date at the top. The full history of this page is public in the repository.</p>,
      },
      {
        id: 'contact', title: 'Contact',
        body: <p>For questions about this policy, open an issue on {issues} or reach the developer through {author}.</p>,
      },
    ],
  },

  terms: {
    path: '/terms',
    title: 'Terms and Conditions',
    short: 'Terms',
    description: 'The terms for using SmartTrash and its website: MIT licensed, provided as is, and every deletion is confirmed by you.',
    lead: 'SmartTrash is free, open-source software. These terms explain how the MIT License applies, what you are responsible for when you clean your disk, and the rules for using this website.',
    glance: [
      { icon: 'code', title: 'Free and open source', text: 'The app is released under the MIT License, which you can read in full on GitHub.' },
      { icon: 'check', title: 'You approve every deletion', text: 'Nothing is removed until you confirm it, and you decide what goes.' },
      { icon: 'alert', title: 'Provided as is', text: 'There is no warranty. Keep backups of anything you cannot afford to lose.' },
      { icon: 'shield', title: 'Use it responsibly', text: 'Run it only on computers and accounts that you own or manage.' },
    ],
    sections: [
      {
        id: 'agreement', title: 'Agreement',
        body: <p>These terms apply to the SmartTrash software (“the app”) and to this website (“the website”), both provided by the SmartTrash project, which is designed and developed by <b>{SITE.author}</b> ({author}). By using the app or the website, you agree to these terms. If you do not agree, please do not use them.</p>,
      },
      {
        id: 'license', title: 'The software license',
        body: <>
          <p>The app is open source under the {ext(`${SITE.repo}/blob/main/LICENSE`, 'MIT License')}. The license gives you the right to use, copy, modify, merge, publish, distribute, sublicense and sell copies of the software, provided the copyright and license notice are included.</p>
          <p>The MIT License governs your rights to the software itself. These terms add guidance on using it responsibly and cover the website. If they ever conflict with the MIT License about the software, the MIT License takes precedence.</p>
        </>,
      },
      {
        id: 'what-it-does', title: 'What SmartTrash does',
        body: <>
          <p>SmartTrash looks for files and folders that can usually be rebuilt, such as dependency folders, build outputs and caches. It shows what each one is and how to rebuild it, and removes items only after you confirm. By default, removed items go to the system Trash or Recycle Bin. Permanent deletion is off unless you turn it on.</p>
          <p>Risk levels, rebuild hints and protected paths reflect the project’s best understanding of each tool and operating system. They are guidance, not a guarantee that a particular item is safe to remove on your system.</p>
        </>,
      },
      {
        id: 'your-responsibilities', title: 'Your responsibilities',
        body: <>
          <p>When you use SmartTrash, you agree to:</p>
          <ul>
            <li><b>Review before you confirm.</b> Check each item before you approve it. You decide what is removed.</li>
            <li><b>Keep backups.</b> Keep current backups of anything important. Items can become impossible to recover, for example after you empty the Trash, run <code>purge</code>, use permanent mode, or when Windows deletes an item that is too large for the Recycle Bin.</li>
            <li><b>Use your own systems.</b> Run SmartTrash only on computers and accounts that you own or are authorized to manage.</li>
            <li><b>Respect retention duties.</b> Do not use it to remove data that you are legally or contractually required to keep.</li>
            <li><b>Keep the safeguards.</b> Override protections, for example with <code>--allow-elevated</code>, only if you understand the consequences.</li>
          </ul>
        </>,
      },
      {
        id: 'no-warranty', title: 'No warranty',
        body: <p>The app and the website are provided “as is” and “as available”, without warranty of any kind, express or implied, including the warranties of merchantability, fitness for a particular purpose and non-infringement. We do not warrant that they will be error-free, that every regenerable item will be found, or that removed items can always be restored.</p>,
      },
      {
        id: 'liability', title: 'Limitation of liability',
        body: <>
          <p>To the fullest extent permitted by law, the author and contributors are not liable for any claim, damages or other liability, whether in contract, tort or otherwise, arising from or in connection with the app, the website or their use. This includes loss of data, loss of time and the cost of rebuilding or recovering files.</p>
          <p>Some jurisdictions do not allow certain warranties to be excluded or liability to be limited. Where that is the case, those exclusions and limits apply to the fullest extent the law allows.</p>
        </>,
      },
      {
        id: 'website-use', title: 'Using this website',
        body: <>
          <p>The documentation and commands on this website are provided for general guidance and may contain mistakes or fall out of date. Read commands before you run them; running them is your choice and your responsibility.</p>
          <p>Please do not try to disrupt or overload the website, gain unauthorized access to it or to its hosting, or use it to distribute malicious code.</p>
        </>,
      },
      {
        id: 'intellectual-property', title: 'Names, logos and content',
        body: <p>The website’s source, including its text and design, is part of the same repository and is released under the MIT License. The SmartTrash and {SITE.author} names and logos identify the project and its developer. Please do not use them in a way that suggests endorsement or confuses people about who made a modified version.</p>,
      },
      {
        id: 'third-parties', title: 'Third-party services',
        body: <p>The website is hosted by Vercel, the source code is hosted on GitHub, and installing SmartTrash uses tools such as Go and Git from their own publishers. Those services and tools have their own terms, which apply when you use them.</p>,
      },
      {
        id: 'changes', title: 'Changes to these terms',
        body: <p>We may update these terms as the project changes. The date at the top shows the latest version, and the full history is public in the repository. If you keep using the app or the website after a change, you accept the updated terms.</p>,
      },
      {
        id: 'contact', title: 'Contact',
        body: <p>For questions about these terms, open an issue on {issues} or reach the developer through {author}. Our <Link to="/privacy">Privacy Policy</Link> explains how information is handled.</p>,
      },
    ],
  },
};
