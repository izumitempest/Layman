import React, { useState } from 'react';
import { motion, AnimatePresence } from 'motion/react';
import { highlightCode } from '../../lib/syntax';

interface TerminalProps {
  code: string;
}

export function Terminal({ code }: TerminalProps) {
  const lines = code.split('\\n');
  const [copied, setCopied] = useState(false);

  const handleCopy = () => {
    navigator.clipboard.writeText(code);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className="w-full bg-ink-card border border-text-light/10 overflow-hidden shadow-2xl relative group">
      {/* Top Bar */}
      <div className="h-10 border-b border-text-light/10 flex items-center justify-between px-4 bg-[#111009]/50 relative z-10">
        <div className="flex gap-2">
          <div className="w-3 h-3 rounded-full bg-[#3D3D3D]" />
          <div className="w-3 h-3 rounded-full bg-[#3D3D3D]" />
          <div className="w-3 h-3 rounded-full bg-[#3D3D3D]" />
        </div>
        <div className="font-mono text-[11px] text-text-light/40 absolute left-1/2 -translate-x-1/2">main.dvn</div>
        
        {/* Copy Button */}
        <button 
          onClick={handleCopy}
          className="text-text-light/40 hover:text-text-light transition-colors p-1"
          aria-label="Copy code"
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
      </div>

      {/* Code Area */}
      <div className="p-6 overflow-x-auto min-h-[340px]">
        <table className="w-full border-spacing-0 border-collapse relative z-0">
          <tbody>
            <AnimatePresence mode="popLayout">
              {lines.map((line, i) => (
                <motion.tr 
                  key={code + "-" + i}
                  initial={{ opacity: 0, y: 8 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: -10, transition: { duration: 0.2, delay: i * 0.02 } }}
                  transition={{ 
                    duration: 0.3, 
                    ease: "easeOut",
                    delay: i * 0.03 // staggered in
                  }}
                  style={{ willChange: "transform, opacity" }}
                >
                  <td className="font-mono text-[12px] text-text-light/25 select-none w-8 text-right pr-4 align-top py-[2px] border-r border-text-light/5">
                    {i + 1}
                  </td>
                  <td className="font-mono text-[14px] leading-[1.6] pl-4 whitespace-pre-wrap break-all text-text-light align-top py-[2px] code-wrap-container">
                    {highlightCode(line, 'layman')}
                  </td>
                </motion.tr>
              ))}
            </AnimatePresence>
          </tbody>
        </table>
      </div>
    </div>
  );
}
