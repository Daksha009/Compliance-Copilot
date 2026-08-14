"use client";

import { useLayoutEffect, useRef, type ReactNode } from "react";
import gsap from "gsap";

export function Reveal({
  children,
  className,
  delay = 0,
  distance = 12,
}: {
  children: ReactNode;
  className?: string;
  delay?: number;
  distance?: number;
}) {
  const ref = useRef<HTMLDivElement | null>(null);

  useLayoutEffect(() => {
    if (!ref.current) return;

    const ctx = gsap.context(() => {
      const items = ref.current?.querySelectorAll("[data-reveal-item]") ?? [];

      gsap.fromTo(
        ref.current,
        { opacity: 0, y: distance },
        {
          opacity: 1,
          y: 0,
          duration: 0.55,
          delay,
          ease: "power2.out",
          clearProps: "opacity,transform",
        }
      );

      if (items.length > 0) {
        gsap.fromTo(
          items,
          { opacity: 0, y: 10 },
          {
            opacity: 1,
            y: 0,
            duration: 0.45,
            delay: delay + 0.04,
            stagger: 0.04,
            ease: "power2.out",
            clearProps: "opacity,transform",
          }
        );
      }
    }, ref);

    return () => ctx.revert();
  }, [delay, distance]);

  return (
    <div ref={ref} className={className}>
      {children}
    </div>
  );
}
