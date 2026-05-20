import React from 'react';
import { motion } from 'motion/react';

export function Philosophy() {
  return (
    <section className="w-full bg-parchment bg-texture-light py-32 z-40 relative px-6 [clip-path:polygon(0_4vw,_100%_0,_100%_100%,_0_100%)]">
      <div className="max-w-[680px] mx-auto text-center">
        
        <div className="font-sans font-medium text-[13px] tracking-[0.1em] text-accent uppercase mb-16">
          The Philosophy
        </div>

        <motion.h3 
          initial={{ opacity: 0, scale: 0.97 }}
          whileInView={{ opacity: 1, scale: 1 }}
          viewport={{ once: true, margin: "-100px" }}
          transition={{ duration: 1, ease: [0.16, 1, 0.3, 1] }}
          className="font-serif italic text-[32px] md:text-[36px] leading-[1.3] text-text-dark mb-16"
        >
          "A programming language is a human artifact. It should be designed for the human first, and the machine second."
        </motion.h3>

        <div className="space-y-8 text-left">
          {[
            "Every syntactic decision in Layman was made by asking a single question: would a person who has never programmed before be able to read this line and understand what it does?",
            "The semicolon serves the parser, not the programmer. The curly brace is a delimiter for a machine that cannot count indentation. The asterisk means multiplication in mathematics — but only if you already know that.",
            "Layman removes none of the capability. It removes only the noise."
          ].map((text, i) => (
            <motion.p 
              key={i}
              initial={{ opacity: 0, y: 15 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true, margin: "-50px" }}
              transition={{ duration: 0.8, delay: i * 0.2, ease: "easeOut" }}
              className="font-lora text-[18px] text-text-dark/85 leading-[1.8]"
            >
              {text}
            </motion.p>
          ))}
        </div>

        <div className="w-12 h-[1px] bg-accent mx-auto my-16" />

        <div className="grid grid-cols-1 md:grid-cols-2 gap-x-12 gap-y-10 text-left">
          {[
            { num: "01", text: "Keywords are English words, not symbols." },
            { num: "02", text: "One way to express each concept." },
            { num: "03", text: "Errors belong at compile time, not runtime." },
            { num: "04", text: "The standard library covers 90% of real use cases." }
          ].map((principle, i) => (
            <motion.div 
              key={i}
              initial={{ opacity: 0, x: -10 }}
              whileInView={{ opacity: 1, x: 0 }}
              viewport={{ once: true, margin: "-50px" }}
              transition={{ duration: 0.6, delay: i * 0.1 }}
              className="flex items-start gap-4"
            >
              <div className="font-serif italic text-[24px] tracking-tight text-accent pt-1">
                {principle.num}
              </div>
              <div className="font-sans font-medium text-[16px] text-text-dark leading-relaxed pt-2">
                {principle.text}
              </div>
            </motion.div>
          ))}
        </div>

      </div>
    </section>
  );
}
