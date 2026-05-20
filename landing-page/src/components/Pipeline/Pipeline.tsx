import React from 'react';
import { motion, useInView } from 'motion/react';
import { useRef } from 'react';

const FlowLine = ({ delay = 0, isMobile = false }) => {
  return (
    <div className={"flex items-center justify-center relative " + (isMobile ? 'h-16 w-full py-2' : 'w-24 h-full px-2')}>
      <svg 
        className={(isMobile ? 'h-full w-2' : 'w-full h-2') + " text-accent/60"}
        {...(isMobile ? { viewBox: "0 0 2 100", preserveAspectRatio: "none" } : { viewBox: "0 0 100 2", preserveAspectRatio: "none" })}
      >
        {isMobile ? (
          <>
            <motion.line
              x1="1" y1="0" x2="1" y2="100"
              stroke="currentColor"
              strokeWidth="2"
              strokeDasharray="4 6"
              initial={{ strokeDashoffset: 100 }}
              animate={{ strokeDashoffset: 0 }}
              transition={{ duration: 1.5, repeat: Infinity, ease: "linear" }}
            />
            <polygon points="0,95 2,100 4,95" fill="currentColor" transform="translate(-1,0)"/>
          </>
        ) : (
          <>
            <motion.line 
              x1="0" y1="1" x2="100" y2="1" 
              stroke="currentColor" 
              strokeWidth="2"
              strokeDasharray="4 6"
              initial={{ strokeDashoffset: 100 }}
              animate={{ strokeDashoffset: 0 }}
              transition={{ duration: 1.5, repeat: Infinity, ease: "linear" }}
            />
            <polygon points="95,0 100,1 95,2" fill="currentColor" transform="translate(0, -0.5)"/>
          </>
        )}
      </svg>
    </div>
  );
};

const PipelineNode = ({ category, title, description, delay = 0 }: any) => {
  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, margin: "-100px" }}
      transition={{ duration: 0.6, delay }}
      className="bg-white border border-text-dark/20 p-6 flex-1 min-w-[240px] flex flex-col items-center text-center shadow-sm"
    >
      <div className="font-sans text-[11px] font-medium tracking-[0.12em] text-accent uppercase mb-3">
        {category}
      </div>
      <div className="font-sans font-medium text-[18px] text-text-dark mb-2 whitespace-pre-line">
        {title}
      </div>
      <div className="font-lora italic text-[14px] text-secondary-text">
        {description}
      </div>
    </motion.div>
  );
};

export function Pipeline() {
  const containerRef = useRef(null);

  const features = [
    {
      title: "Static Type Inference",
      desc: "The compiler analyzes every variable at build time. Type conflicts are errors, not crashes.",
      icon: (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="w-8 h-8 text-text-dark">
          <rect x="4" y="4" width="16" height="16" strokeLinecap="square" />
          <line x1="4" y1="10" x2="20" y2="10" />
          <line x1="10" y1="4" x2="10" y2="20" />
        </svg>
      )
    },
    {
      title: "Native Concurrency",
      desc: "Background threads map directly to Go goroutines. No async/await. No callback hell.",
      icon: (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="w-8 h-8 text-text-dark">
          <path d="M8 4v16" />
          <path d="M16 4v16" strokeDasharray="4 4" />
        </svg>
      )
    },
    {
      title: "Integrated LSP",
      desc: "Ship the language server with the compiler. Red underlines and tooltips in VS Code, out of the box.",
      icon: (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="w-8 h-8 text-text-dark">
          <polyline points="4 7 4 4 20 4 20 7" />
          <line x1="9" y1="20" x2="15" y2="20" />
          <line x1="12" y1="4" x2="12" y2="20" />
        </svg>
      )
    },
    {
      title: "Built-in Systems Library",
      desc: "HTTP, JSON, subprocess automation, and BDD testing are part of the language core — not a package you install.",
      icon: (
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" className="w-8 h-8 text-text-dark">
          <polygon points="12 2 22 8.5 22 15.5 12 22 2 15.5 2 8.5" strokeLinejoin="miter" />
        </svg>
      )
    }
  ];

  return (
    <section id="pipeline" className="w-full bg-parchment bg-texture-light py-32 z-40 relative [clip-path:polygon(0_4vw,_100%_0,_100%_100%,_0_100%)] -mt-[4vw]">
      <div className="max-w-[900px] mx-auto px-6 pt-8">
        
        <div className="text-center mb-16">
          <div className="font-sans font-medium text-[13px] tracking-[0.1em] text-accent uppercase mb-6">
            How It Works
          </div>
          <h2 className="font-serif text-[42px] md:text-[52px] leading-[1.1] text-text-dark">
            From sentence to silicon.
          </h2>
        </div>

        {/* Pipeline Diagram */}
        <div className="flex flex-col md:flex-row items-stretch justify-center w-full mb-24" ref={containerRef}>
          <PipelineNode 
            delay={0.1}
            category="SOURCE"
            title={"English Source\n(.dvn file)"}
            description="Human-readable. Version-controllable."
          />
          <div className="hidden md:block"><FlowLine /></div>
          <div className="md:hidden"><FlowLine isMobile={true} /></div>
          <PipelineNode 
            delay={0.25}
            category="COMPILER"
            title={"Layman Compiler\n(Written in Go)"}
            description="Lexer → Type Inferrer → Transpiler → go build"
          />
          <div className="hidden md:block"><FlowLine /></div>
          <div className="md:hidden"><FlowLine isMobile={true} /></div>
          <PipelineNode 
            delay={0.4}
            category="OUTPUT"
            title={"Native Binary\n(Any Platform)"}
            description="< 5MB. Runs without Go installed."
          />
        </div>

        {/* Feature Grid */}
        <div className="grid grid-cols-1 md:grid-cols-2 gap-px bg-text-dark/15 border border-text-dark/15">
          {features.map((feature, i) => (
            <div 
              key={i} 
              className="bg-parchment p-8 pb-10 group relative transition-all duration-200 overflow-hidden"
            >
              <div className="absolute top-0 bottom-0 left-0 w-0 bg-accent transition-all duration-200 group-hover:w-[3px]" />
              <div className="mb-6 opacity-80 group-hover:opacity-100 transition-opacity">
                {feature.icon}
              </div>
              <h4 className="font-sans font-medium text-[18px] text-text-dark mb-3 transition-transform duration-200 group-hover:translate-x-1">
                {feature.title}
              </h4>
              <p className="font-lora text-[16px] text-secondary-text leading-relaxed">
                {feature.desc}
              </p>
            </div>
          ))}
        </div>

      </div>
    </section>
  );
}
