import React, { useEffect, useState } from 'react';
import { motion } from 'motion/react';
import { Canvas } from '@react-three/fiber';
import { StarField } from './StarField';

export function ClosingCTA() {
  const [isMobile, setIsMobile] = useState(false);
  useEffect(() => {
    const checkMobile = () => setIsMobile(window.innerWidth < 768);
    checkMobile();
    window.addEventListener('resize', checkMobile);
    return () => window.removeEventListener('resize', checkMobile);
  }, []);

  return (
    <section className="relative w-full h-[600px] bg-ink flex items-center justify-center overflow-hidden z-20">
      {/* 3D Background */}
      <div className="absolute inset-0 z-0">
        {!isMobile ? (
          <Canvas camera={{ position: [0, 0, 500], fov: 60 }} frameloop="always">
            <StarField />
          </Canvas>
        ) : (
          <div className="w-full h-full bg-[radial-gradient(ellipse_at_center,rgba(255,255,255,0.05)_0%,transparent_100%)]" />
        )}
      </div>

      <div className="relative z-10 flex flex-col items-center text-center px-6">
        <motion.div
          initial={{ opacity: 0, y: -30 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 1, ease: [0.16, 1, 0.3, 1] }}
          className="font-serif text-[64px] md:text-[96px] text-white tracking-[-0.02em] leading-none mb-6"
        >
          Layman
        </motion.div>

        <motion.div
          initial={{ opacity: 0, y: 15 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.8, delay: 0.2 }}
          className="font-sans font-medium text-[14px] tracking-[0.12em] text-text-light/50 uppercase mb-8"
        >
          v0.1.0  ·  Public Alpha
        </motion.div>

        <motion.div
          initial={{ opacity: 0, y: 15 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.8, delay: 0.3 }}
          className="font-lora italic text-[18px] text-text-light/70 mb-12"
        >
          A language for humans who build things that run at machine speed.
        </motion.div>

        <motion.div 
          initial={{ opacity: 0, y: 15 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true }}
          transition={{ duration: 0.6, delay: 0.4 }}
          className="flex flex-col sm:flex-row items-center gap-4 mb-24"
        >
          <a href="#install" className="font-sans text-[14px] font-medium tracking-[0.06em] text-white bg-accent hover:bg-accent-hover px-7 py-[14px] transition-colors flex items-center justify-center min-w-[160px] cursor-pointer">
            Get Started
          </a>
          <a href="#github" className="font-sans text-[14px] font-medium tracking-[0.06em] text-text-light border border-text-light/50 hover:border-text-light px-7 py-[14px] transition-colors flex items-center justify-center min-w-[160px] cursor-pointer">
            View on GitHub
          </a>
        </motion.div>
      </div>

      <motion.div 
        className="absolute bottom-8 w-full text-center font-sans text-[12px] text-text-light/35 z-10"
        initial={{ opacity: 0 }}
        whileInView={{ opacity: 1 }}
        viewport={{ once: true }}
        transition={{ duration: 0.8, delay: 0.8 }}
      >
        Built with Go. Designed for humans.  ·  MIT License  ·  <a href="#github" className="hover:text-text-light/70 underline cursor-pointer transition-colors relative z-20 pt-2 pb-2">GitHub</a>
      </motion.div>
    </section>
  );
}
