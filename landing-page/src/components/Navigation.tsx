import React, { useEffect, useState } from 'react';
import { cn } from '../lib/utils';

export function Navigation() {
  const [scrolled, setScrolled] = useState(false);
  const [progress, setProgress] = useState(0);

  useEffect(() => {
    const handleScroll = () => {
      const windowHeight = window.innerHeight;
      const documentHeight = document.documentElement.scrollHeight - windowHeight;
      const scrollY = window.scrollY;
      
      setProgress(Math.max(0, Math.min(100, (scrollY / documentHeight) * 100)));
      setScrolled(scrollY > 50);
    };

    window.addEventListener('scroll', handleScroll, { passive: true });
    return () => window.removeEventListener('scroll', handleScroll);
  }, []);

  return (
    <>
      {/* Progress bar */}
      <div 
        className="fixed top-0 left-0 h-[2px] bg-accent z-[1000] origin-left"
        style={{ width: progress + "%" }}
      />
      
      <nav className={cn(
        "fixed top-0 left-0 right-0 z-50 flex items-center justify-between px-6 md:px-12 h-16 transition-all duration-300",
        scrolled ? "backdrop-blur-[12px] border-b border-white/5 bg-ink/10" : "bg-transparent"
      )}>
        <div className="font-sans font-medium text-[14px] text-text-light">Layman</div>
        
        <div className="flex items-center gap-6 text-[14px] font-sans">
          <a href="#syntax" className="text-text-light/80 hover:text-text-light transition-colors">Syntax</a>
          <a href="#pipeline" className="text-text-light/80 hover:text-text-light transition-colors">How It Works</a>
          <a href="#github" className="text-text-light/80 hover:text-text-light transition-colors">GitHub</a>
        </div>
      </nav>
    </>
  );
}
