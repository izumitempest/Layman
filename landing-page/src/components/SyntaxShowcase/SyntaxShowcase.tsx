import React, { useState } from 'react';
import { motion } from 'motion/react';
import { codeExamples } from '../../lib/codeExamples';
import { Terminal } from './Terminal';
import { cn } from '../../lib/utils';

type TabKey = 'VARIABLES' | 'FUNCTIONS' | 'CONCURRENCY' | 'WEB_REQUESTS' | 'ERROR_HANDLING';

const TABS: { id: TabKey; label: string }[] = [
  { id: 'VARIABLES', label: 'Variables' },
  { id: 'FUNCTIONS', label: 'Functions' },
  { id: 'CONCURRENCY', label: 'Concurrency' },
  { id: 'WEB_REQUESTS', label: 'Web Requests' },
  { id: 'ERROR_HANDLING', label: 'Error Handling' },
];

export function SyntaxShowcase() {
  const [activeTab, setActiveTab] = useState<TabKey>('VARIABLES');

  return (
    <section id="syntax" className="w-full bg-ink py-32 z-30 relative">
      <div className="max-w-7xl mx-auto px-6 md:px-12 flex flex-col md:flex-row gap-16 lg:gap-24 items-center">
        
        <div className="w-full md:w-[45%]">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            whileInView={{ opacity: 1, y: 0 }}
            viewport={{ once: true, margin: "-100px" }}
            transition={{ duration: 0.6 }}
          >
            <div className="font-sans font-medium text-[13px] tracking-[0.1em] text-accent uppercase mb-6">
              The Syntax
            </div>
            <h2 className="font-serif text-[42px] md:text-[52px] leading-[1.1] text-text-light mb-8">
              Code that reads<br/>like a sentence.
            </h2>
            <p className="font-lora text-[17px] text-text-light/75 leading-relaxed mb-12">
              Layman eliminates every piece of syntax that exists purely to 
              satisfy the machine. No semicolons. No curly braces. No arbitrary 
              operator symbols. Every keyword was chosen because a human being 
              would naturally speak it out loud.
            </p>

            <div className="flex flex-wrap gap-x-6 gap-y-4">
              {TABS.map((tab) => (
                <button
                  key={tab.id}
                  onClick={() => setActiveTab(tab.id)}
                  className={cn(
                    "font-sans text-[14px] pb-2 border-b-2 transition-all cursor-pointer relative",
                    activeTab === tab.id 
                      ? "text-text-light border-accent" 
                      : "text-text-light/40 border-transparent hover:text-text-light/70"
                  )}
                >
                  {tab.label}
                </button>
              ))}
            </div>
          </motion.div>
        </div>

        <div className="w-full md:w-[55%]">
          <motion.div
            initial={{ opacity: 0, x: 20 }}
            whileInView={{ opacity: 1, x: 0 }}
            viewport={{ once: true, margin: "-100px" }}
            transition={{ duration: 0.8, delay: 0.2 }}
            className="w-full"
          >
            <Terminal code={codeExamples[activeTab]} />
          </motion.div>
        </div>

      </div>
    </section>
  );
}
