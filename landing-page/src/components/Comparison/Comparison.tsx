import React, { useRef, useEffect, useState } from 'react';
import gsap from 'gsap';
import { ScrollTrigger } from 'gsap/ScrollTrigger';
import { codeExamples } from '../../lib/codeExamples';
import { highlightCode } from '../../lib/syntax';

gsap.registerPlugin(ScrollTrigger);

export function Comparison() {
  const sectionRef = useRef<HTMLElement>(null);
  const leftPanelRef = useRef<HTMLDivElement>(null);
  const rightPanelRef = useRef<HTMLDivElement>(null);
  const dividerRef = useRef<HTMLDivElement>(null);
  const overlayRef = useRef<HTMLDivElement>(null);
  const leftBgRef = useRef<HTMLDivElement>(null);
  const lineCounterRef = useRef<HTMLSpanElement>(null);
  const leftCodeRef = useRef<HTMLDivElement>(null);

  const [isMobile, setIsMobile] = useState(false);

  useEffect(() => {
    const checkMobile = () => setIsMobile(window.innerWidth < 768);
    checkMobile();
    window.addEventListener('resize', checkMobile);
    return () => window.removeEventListener('resize', checkMobile);
  }, []);

  useEffect(() => {
    // Media query check - only do scroll trigger on desktop
    if (window.innerWidth < 768) {
      // Setup simple fallback for mobile directly via CSS classes or initial states
      if (leftPanelRef.current) leftPanelRef.current.style.transform = "translateX(0)";
      if (rightPanelRef.current) rightPanelRef.current.style.transform = "translateX(0)";
      if (dividerRef.current) dividerRef.current.style.transform = "scaleY(1)";
      return;
    }

    const ctx = gsap.context(() => {
      const tl = gsap.timeline({
        scrollTrigger: {
          trigger: sectionRef.current,
          start: "top top",
          end: "+=200%",
          pin: true,
          scrub: 1,
        }
      });

      // 0 -> 0.2: Panels slide in
      tl.to(leftPanelRef.current, { x: "0%", ease: "none", duration: 0.2 }, 0);
      tl.to(rightPanelRef.current, { x: "0%", ease: "none", duration: 0.2 }, 0);
      tl.to(dividerRef.current, { scaleY: 1, ease: "none", duration: 0.2 }, 0);

      // 0.4 -> 0.7: Highlight scan & counter
      if (leftCodeRef.current && lineCounterRef.current) {
        const dLineCount = 29; // Hardcoded rust dummy code line count conceptually
        tl.to({ val: 0 }, {
          val: dLineCount,
          duration: 0.3,
          ease: "none",
          onUpdate: function() {
            if (lineCounterRef.current) {
              lineCounterRef.current.innerText = Math.floor(this.targets()[0].val).toString();
            }
          }
        }, 0.4);

        // Scan effect - we just tween a custom CSS var or pseudo to make it look like scanning
        // For simplicity, we can fade the whole code block in and out slightly as if reading
        tl.to(leftCodeRef.current, { opacity: 0.65, duration: 0.15, ease: "none" }, 0.4);
        tl.to(leftCodeRef.current, { opacity: 0.3, duration: 0.15, ease: "none" }, 0.55);
      }

      // 0.75: Overlay text fades in
      tl.to(overlayRef.current, { opacity: 1, duration: 0.1, ease: "none" }, 0.75);

      // 0.85 - 1.0: Overlay fades out, Dim left, Brighten right
      tl.to(overlayRef.current, { opacity: 0, duration: 0.15, ease: "none" }, 0.85);
      tl.to(leftBgRef.current, { opacity: 0.5, duration: 0.15, ease: "none" }, 0.85);
      tl.to(rightPanelRef.current, { backgroundColor: "#1A1612", duration: 0.15, ease: "none" }, 0.85);
      
    }, sectionRef);

    return () => ctx.revert();
  }, []);

  return (
    <section ref={sectionRef} className="w-full min-h-[100vh] md:h-[100vh] bg-ink relative overflow-hidden flex flex-col md:flex-row z-50">
      
      {/* Left Panel */}
      <div 
        ref={leftPanelRef} 
        className="w-full md:w-1/2 h-full relative"
        style={isMobile ? undefined : { transform: "translateX(-100%)" }} // Handled via component setup correctly for desktop
      >
        <div ref={leftBgRef} className="absolute inset-0 bg-[#0A0905] z-0 opacity-0 transition-none" />
        
        <div className="relative z-10 w-full h-full p-8 md:p-16 flex flex-col h-full">
          <div className="flex items-center gap-4 mb-12">
            <div className="font-sans font-medium text-[12px] tracking-[0.1em] text-text-light/40 uppercase">
              Traditional Approach
            </div>
            <div className="border border-accent px-2 py-0.5">
              <span className="font-mono text-[12px] text-accent">rust</span>
            </div>
          </div>
          
          <div 
            ref={leftCodeRef} 
            className="font-mono text-[13px] md:text-[14px] text-[#A09D94] leading-[1.6] opacity-30 flex-1 overflow-hidden code-wrap-container"
          >
            {highlightCode(codeExamples.COMPARE_RUST, 'rust')}
          </div>

          <div className="mt-8 font-mono text-[14px] text-accent/80 flex items-center gap-4">
            <div className="w-8 h-[1px] bg-accent/30" />
            <span><span ref={lineCounterRef}>0</span> LINES OF BOILERPLATE</span>
          </div>
        </div>
      </div>

      {/* Center Divider - desktop only */}
      <div 
        ref={dividerRef}
        className="hidden md:block absolute top-0 bottom-0 left-1/2 w-[1px] bg-accent z-20 origin-top"
        style={{ transform: "scaleY(0)" }}
      />
      {/* Mobile divider */}
      <div className="md:hidden h-[1px] w-full bg-accent z-20" />

      {/* Right Panel */}
      <div 
        ref={rightPanelRef} 
        className="w-full md:w-1/2 h-full bg-ink relative"
        style={isMobile ? undefined : { transform: "translateX(100%)" }}
      >
        <div className="relative z-10 w-full h-full p-8 md:p-16 flex flex-col h-full">
          <div className="flex items-center gap-4 mb-12">
            <div className="font-sans font-medium text-[12px] tracking-[0.1em] text-text-light/40 uppercase">
              Layman
            </div>
            <div className="border border-accent px-2 py-0.5 bg-accent/10">
              <span className="font-mono text-[12px] text-accent">.dvn</span>
            </div>
          </div>
          
          <div className="font-mono text-[13px] md:text-[14px] leading-[1.6] text-text-light flex-1 overflow-hidden code-wrap-container">
            {highlightCode(codeExamples.COMPARE_LAYMAN, 'layman')}
          </div>

          <div className="mt-8 font-mono text-[14px] text-code-string/80 flex items-center gap-4">
            <div className="w-8 h-[1px] bg-code-string/30" />
            <span>5 LINES TOTAL</span>
          </div>
        </div>
      </div>

      {/* Overlay Text */}
      <div 
        ref={overlayRef}
        className="absolute inset-0 z-30 pointer-events-none flex flex-col items-center justify-center opacity-0 bg-ink/80 backdrop-blur-[2px]"
      >
        <h3 className="font-serif text-[42px] md:text-[52px] text-white">Same result.</h3>
        <p className="font-sans text-[18px] md:text-[20px] text-text-light/60 mt-4">A fraction of the cognitive overhead.</p>
      </div>

    </section>
  );
}
