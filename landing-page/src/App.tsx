import React, { useState, useEffect, Suspense } from 'react';
import { motion, AnimatePresence } from 'motion/react';
import { Navigation } from './components/Navigation';
import { Cursor } from './components/Cursor';

const Hero = React.lazy(() => import('./components/Hero/Hero').then(m => ({ default: m.Hero })));
const FeatureStrip = React.lazy(() => import('./components/FeatureStrip/FeatureStrip').then(m => ({ default: m.FeatureStrip })));
const SyntaxShowcase = React.lazy(() => import('./components/SyntaxShowcase/SyntaxShowcase').then(m => ({ default: m.SyntaxShowcase })));
const Pipeline = React.lazy(() => import('./components/Pipeline/Pipeline').then(m => ({ default: m.Pipeline })));
const Comparison = React.lazy(() => import('./components/Comparison/Comparison').then(m => ({ default: m.Comparison })));
const Philosophy = React.lazy(() => import('./components/Philosophy/Philosophy').then(m => ({ default: m.Philosophy })));
const Install = React.lazy(() => import('./components/Install/Install').then(m => ({ default: m.Install })));
const ClosingCTA = React.lazy(() => import('./components/ClosingCTA/ClosingCTA').then(m => ({ default: m.ClosingCTA })));

function PageLoader({ onComplete }: { onComplete: () => void }) {
  useEffect(() => {
    // Total 1.2 seconds loader
    const timer = setTimeout(onComplete, 1200);
    return () => clearTimeout(timer);
  }, [onComplete]);

  return (
    <motion.div 
      className="fixed inset-0 z-[9999] bg-ink flex items-center justify-center cursor-none"
      exit={{ opacity: 0 }}
      transition={{ duration: 0.4 }}
    >
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        exit={{ opacity: 0 }}
        transition={{ duration: 0.4 }}
        className="font-serif text-[48px] md:text-[64px] text-text-light tracking-[-0.02em]"
      >
        Layman
      </motion.div>
    </motion.div>
  );
}

export default function App() {
  const [loading, setLoading] = useState(true);

  return (
    <>
      <Cursor />
      
      <AnimatePresence>
        {loading ? (
          <PageLoader key="loader" onComplete={() => setLoading(false)} />
        ) : null}
      </AnimatePresence>
      
      {!loading && (
        <Suspense fallback={<div className="min-h-screen bg-ink" />}>
          <Navigation />
          <Hero />
          <FeatureStrip />
          <SyntaxShowcase />
          <Pipeline />
          <Comparison />
          <Philosophy />
          <Install />
          <ClosingCTA />
        </Suspense>
      )}
    </>
  );
}
