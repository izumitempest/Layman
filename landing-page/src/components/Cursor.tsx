import React, { useEffect, useRef, useState } from 'react';

export function Cursor() {
  const cursorRef = useRef<HTMLDivElement>(null);
  const [isHovering, setIsHovering] = useState(false);

  useEffect(() => {
    // Only run on desktop
    if (window.innerWidth < 768) return;

    let mouseX = window.innerWidth / 2;
    let mouseY = window.innerHeight / 2;
    let cursorX = mouseX;
    let cursorY = mouseY;
    
    const onMouseMove = (e: MouseEvent) => {
      mouseX = e.clientX;
      mouseY = e.clientY;
      
      const target = e.target as HTMLElement;
      if (
        target.tagName.toLowerCase() === 'a' ||
        target.tagName.toLowerCase() === 'button' ||
        target.closest('a') ||
        target.closest('button') ||
        target.classList.contains('cursor-pointer') ||
        target.closest('.cursor-pointer')
      ) {
        setIsHovering(true);
      } else {
        setIsHovering(false);
      }
    };

    window.addEventListener('mousemove', onMouseMove);

    const updateCursor = () => {
      const dx = mouseX - cursorX;
      const dy = mouseY - cursorY;
      
      // Lerp
      cursorX += dx * 0.12;
      cursorY += dy * 0.12;
      
      if (cursorRef.current) {
        cursorRef.current.style.transform = "translate3d(" + cursorX + "px, " + cursorY + "px, 0)";
      }
      
      requestAnimationFrame(updateCursor);
    };
    
    let frame = requestAnimationFrame(updateCursor);

    return () => {
      window.removeEventListener('mousemove', onMouseMove);
      cancelAnimationFrame(frame);
    };
  }, []);

  // Hide on mobile (breakpoint 768px handled by css/JS, but we can also use media query)
  return (
    <div
      ref={cursorRef}
      className={"fixed top-0 left-0 pointer-events-none z-[9999] hidden md:block transition-all duration-150 ease-out -ml-[4px] -mt-[4px] " + (
        isHovering 
          ? 'w-8 h-8 rounded-full border border-accent bg-transparent -ml-[16px] -mt-[16px] scale-100' 
          : 'w-2 h-2 rounded-full bg-accent scale-100'
      )}
      style={{
        transform: 'translate3d(-100px, -100px, 0)',
        willChange: 'transform'
      }}
    />
  );
}
