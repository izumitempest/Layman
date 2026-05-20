import React, { useState } from 'react';
import { motion } from 'motion/react';

export function Install() {
  const [copied, setCopied] = useState(false);
  const installCmd = "curl -fsSL https://get.layman.dev | bash";

  const handleCopy = () => {
    navigator.clipboard.writeText(installCmd);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <section id="install" className="w-full bg-parchment bg-texture-light pt-24 pb-32 z-40 relative px-6">
      <div className="max-w-[700px] mx-auto text-center">
        
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true, margin: "-50px" }}
          transition={{ duration: 0.6 }}
        >
          <div className="font-sans font-medium text-[13px] tracking-[0.1em] text-accent uppercase mb-6">
            Quick Start
          </div>
          <h2 className="font-serif text-[42px] leading-[1.1] text-text-dark mb-8">
            Install the compiler.
          </h2>
          <p className="font-lora text-[18px] text-secondary-text mb-12">
            A single statically-linked binary. No dependencies, no heavy toolchains.
          </p>
        </motion.div>

        <motion.div 
          initial={{ opacity: 0, y: 20 }}
          whileInView={{ opacity: 1, y: 0 }}
          viewport={{ once: true, margin: "-50px" }}
          transition={{ duration: 0.6, delay: 0.2 }}
          className="w-full max-w-[500px] mx-auto bg-ink-card p-2 pl-6 flex items-center justify-between shadow-2xl relative"
        >
          <div className="font-mono text-[14px] text-text-light/90 overflow-x-auto whitespace-nowrap scrollbar-hide py-3">
            <span className="text-accent select-none mr-4">$</span>
            {installCmd}
          </div>
          <button 
            onClick={handleCopy}
            className="flex-shrink-0 ml-4 bg-white/10 hover:bg-white/20 text-white w-10 h-10 flex items-center justify-center transition-colors border border-white/5 cursor-pointer"
            aria-label="Copy install command"
          >
            {copied ? (
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="square" className="w-4 h-4 text-code-string">
                <polyline points="20 6 9 17 4 12"></polyline>
              </svg>
            ) : (
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="square" className="w-4 h-4">
                <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
              </svg>
            )}
          </button>
        </motion.div>
        
        <motion.div
           initial={{ opacity: 0 }}
           whileInView={{ opacity: 1 }}
           viewport={{ once: true }}
           transition={{ duration: 0.6, delay: 0.4 }}
           className="mt-8 font-sans text-[13px] text-secondary-text/70"
        >
           Supports macOS (Apple Silicon / Intel), Linux (x86_64, arm64), and Windows (WSL2).
        </motion.div>

      </div>
    </section>
  );
}
