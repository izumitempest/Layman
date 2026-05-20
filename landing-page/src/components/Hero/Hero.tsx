import React, { useEffect, useRef, useState } from 'react';
import { motion, useScroll, useTransform } from 'motion/react';
import { Canvas } from '@react-three/fiber';
import { CompilerGlobe } from './CompilerGlobe';

export function Hero() {
  const containerRef = useRef<HTMLDivElement>(null);
  const { scrollYProgress } = useScroll({
    target: containerRef,
    offset: ["start start", "end start"]
  });

  const globeOpacity = useTransform(scrollYProgress, [0, 0.15], [1, 0]);
  const globeScale = useTransform(scrollYProgress, [0, 0.15], [1, 0.8]);
  const globeY = useTransform(scrollYProgress, [0, 0.15], [0, -100]);

  const words = ["Write", "English.", "Ship", "Machine", "Code."];
  
  // Disable 3D on mobile
  const [isMobile, setIsMobile] = useState(false);
  useEffect(() => {
    const checkMobile = () => setIsMobile(window.innerWidth < 768);
    checkMobile();
    window.addEventListener('resize', checkMobile);
    return () => window.removeEventListener('resize', checkMobile);
  }, []);

  return (
    <section ref={containerRef} className="relative w-full h-screen bg-ink flex items-center justify-center overflow-hidden">
      {/* 3D Background */}
      <motion.div 
        className="absolute inset-0 z-0 flex items-center justify-center pt-20"
        style={{ opacity: globeOpacity, scale: globeScale, y: globeY }}
      >
        {!isMobile ? (
          <div className="w-[70vw] h-[70vw] max-w-[800px] max-h-[800px] [mask-image:radial-gradient(ellipse_at_center,black_30%,transparent_70%)]">
            <Canvas camera={{ position: [0, 0, 8], fov: 45 }} frameloop="demand">
              <CompilerGlobe />
            </Canvas>
          </div>
        ) : (
          <div className="w-[70vw] h-[70vw] rounded-full border border-dashed border-accent/30 animate-[spin_60s_linear_infinite]" />
        )}
      </motion.div>

      {/* Content */}
      <div className="relative z-10 flex flex-col items-center text-center px-6 max-w-4xl mx-auto mt-16">
        <motion.div 
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.8, ease: [0.16, 1, 0.3, 1] }}
          className="font-sans font-medium text-[12px] md:text-[14px] text-accent tracking-[0.15em] uppercase mb-8"
        >
          A New Programming Language
        </motion.div>

        <h1 className="font-serif text-[48px] md:text-[80px] lg:text-[96px] leading-[1.1] md:leading-[1.05] text-text-light mb-8 max-w-3xl flex flex-wrap justify-center gap-x-[12px] md:gap-x-[20px]">
          {words.map((word, i) => (
            <motion.span
              key={i}
              className={i >= 2 ? "block w-full sm:inline sm:w-auto" : ""}
              initial={{ opacity: 0, y: 40 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ 
                duration: 0.8, 
                ease: [0.16, 1, 0.3, 1], 
                delay: 0.2 + i * 0.08 
              }}
            >
              {word}
            </motion.span>
          ))}
        </h1>

        <motion.p
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ duration: 1, delay: 0.8 }}
          className="font-lora text-[18px] md:text-[20px] text-text-light/75 max-w-xl mx-auto leading-relaxed mb-12"
        >
          Layman compiles plain-English syntax to optimized Go code, producing standalone native binaries — no runtime required.
        </motion.p>

        <motion.div 
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.6, delay: 1.2 }}
          className="flex flex-col sm:flex-row items-center gap-4 mb-20"
        >
          <a href="#install" className="font-sans text-[14px] font-medium tracking-[0.06em] text-white bg-accent hover:bg-accent-hover px-7 py-[14px] transition-colors flex items-center justify-center min-w-[160px] cursor-pointer">
            Get Started
          </a>
          <a href="#github" className="font-sans text-[14px] font-medium tracking-[0.06em] text-text-light border border-text-light/50 hover:border-text-light px-7 py-[14px] transition-colors flex items-center justify-center min-w-[160px] cursor-pointer">
            View on GitHub
          </a>
        </motion.div>

        <motion.div
          initial={{ opacity: 0, scaleX: 0 }}
          animate={{ opacity: 1, scaleX: 1 }}
          transition={{ duration: 0.8, delay: 1.6 }}
          className="w-12 h-[1px] bg-accent"
        />
      </div>

      {/* Scroll Indicator */}
      <motion.div 
        className="absolute bottom-8 left-1/2 -translate-x-1/2 flex flex-col items-center z-10"
        animate={{ y: [0, 8, 0] }}
        transition={{ duration: 2, repeat: Infinity, ease: "easeInOut" }}
      >
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="square" strokeLinejoin="miter" className="text-text-light/50">
          <path d="M6 9l6 6 6-6" />
        </svg>
      </motion.div>
    </section>
  );
}
