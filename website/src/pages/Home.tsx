import { useLayoutEffect } from 'react';
import { applyPendingScroll } from '../router';
import { Hero } from '../sections/Hero';
import { Features } from '../sections/Features';
import { HowItWorks } from '../sections/HowItWorks';
import { Interfaces } from '../sections/Interfaces';
import { Safety } from '../sections/Safety';
import { ThreeChecks } from '../sections/ThreeChecks';
import { Compare, Cta, Developer, Faq, Install, Marquee, Stats } from '../sections/More';
import { Download } from '../sections/Download';

const useIsoLayoutEffect = typeof window === 'undefined' ? () => {} : useLayoutEffect;

export default function Home() {
  useIsoLayoutEffect(() => { applyPendingScroll(); }, []);
  return (
    <main id="main" className="home">
      <Hero />
      <Marquee />
      <Stats />
      <Features />
      <HowItWorks />
      <Interfaces />
      <Safety />
      <ThreeChecks />
      <Compare />
      <Download />
      <Install />
      <Faq />
      <Developer />
      <Cta />
    </main>
  );
}
