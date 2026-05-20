import React from 'react';
import { motion, useInView } from 'motion/react';
import { useRef, useState, useEffect } from 'react';

function StatCounter({ to, suffix = "", duration = 1.2 }: { to: number, suffix?: string, duration?: number }) {
  const ref = useRef<HTMLSpanElement>(null);
  const inView = useInView(ref, { once: true, margin: "-100px" });
  const [value, setValue] = useState(0);

  useEffect(() => {
    if (inView) {
      let startTime: number;
      let animationFrame: number;

      const updateCounter = (timestamp: number) => {
        if (!startTime) startTime = timestamp;
        const progress = Math.min((timestamp - startTime) / (duration * 1000), 1);
        // easeOutQuart
        const ease = 1 - Math.pow(1 - progress, 4);
        
        setValue(Math.floor(ease * to));

        if (progress < 1) {
          animationFrame = requestAnimationFrame(updateCounter);
        } else {
          setValue(to);
        }
      };

      animationFrame = requestAnimationFrame(updateCounter);
      return () => cancelAnimationFrame(animationFrame);
    }
  }, [inView, to, duration]);

  return <span ref={ref}>{value === to && to === 0 ? "0" : value}{suffix}</span>;
}

export function FeatureStrip() {
  return (
    <section className="relative w-full bg-parchment py-32 bg-texture-light [clip-path:polygon(0_4vw,_100%_0,_100%_100%,_0_100%)] -mt-[4vw] z-20">
      <motion.div 
        initial={{ opacity: 0, y: 30 }}
        whileInView={{ opacity: 1, y: 0 }}
        viewport={{ once: true, margin: "-100px" }}
        transition={{ duration: 0.8, ease: "easeOut" }}
        className="max-w-7xl mx-auto px-6 md:px-12"
      >
        <div className="flex flex-col md:flex-row justify-between relative border-t border-text-dark/10 md:border-t-0 md:border-x-0 pt-16 md:pt-0">
          
          <div className="flex-1 flex flex-col items-center text-center px-4 mb-16 md:mb-0 relative group">
            <h3 className="font-serif text-[72px] leading-none text-text-dark mb-4">
              &lt; <StatCounter to={5} />MB
            </h3>
            <div className="font-sans text-[13px] font-medium tracking-[0.1em] text-accent uppercase mb-3">
              Binary Size
            </div>
            <p className="font-lora text-[16px] text-secondary-text">
              Statically linked output with stripping.
            </p>
          </div>

          <div className="hidden md:block w-[1px] bg-text-dark/15 self-stretch shrink-0" />
          <div className="md:hidden h-[1px] w-full bg-text-dark/10 mb-16" />

          <div className="flex-1 flex flex-col items-center text-center px-4 mb-16 md:mb-0">
            <h3 className="font-serif text-[72px] leading-none text-text-dark mb-4">
              <StatCounter to={0} />
            </h3>
            <div className="font-sans text-[13px] font-medium tracking-[0.1em] text-accent uppercase mb-3">
              Runtime Dependencies
            </div>
            <p className="font-lora text-[16px] text-secondary-text">
              Zero libc/glibc hell. Just copy and run.
            </p>
          </div>

          <div className="hidden md:block w-[1px] bg-text-dark/15 self-stretch shrink-0" />
          <div className="md:hidden h-[1px] w-full bg-text-dark/10 mb-16" />

          <div className="flex-1 flex flex-col items-center text-center px-4">
            <h3 className="font-serif text-[72px] leading-none text-text-dark mb-4">
              <StatCounter to={100} suffix="%" />
            </h3>
            <div className="font-sans text-[13px] font-medium tracking-[0.1em] text-accent uppercase mb-3">
              Native Machine Code
            </div>
            <p className="font-lora text-[16px] text-secondary-text">
              Compiled ahead of time via Go toolchain.
            </p>
          </div>

        </div>

        <div className="mt-24 text-center">
          <p className="font-lora italic text-[18px] text-text-dark/80">
            One compiler. Any platform. No installation on the host machine.
          </p>
        </div>
      </motion.div>
    </section>
  );
}
