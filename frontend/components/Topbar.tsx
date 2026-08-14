"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useLayoutEffect, useRef } from "react";
import gsap from "gsap";

const NAV_ITEMS = [
  { href: "/", label: "Dashboard" },
  { href: "/regulations", label: "Regulations" },
  { href: "/tasks", label: "Tasks" },
  { href: "/gap-analysis", label: "Gaps" },
  { href: "/reports", label: "Reports" },
  { href: "/methodology", label: "Methodology" },
];

export function Topbar() {
  const pathname = usePathname();
  const ref = useRef<HTMLDivElement | null>(null);

  useLayoutEffect(() => {
    if (!ref.current) return;

    const ctx = gsap.context(() => {
      gsap.fromTo(
        ref.current,
        { opacity: 0, y: -14, scale: 0.96 },
        { opacity: 1, y: 0, scale: 1, duration: 0.5, ease: "power2.out" }
      );

      gsap.fromTo(
        "[data-nav-item]",
        { opacity: 0, y: -6 },
        { opacity: 1, y: 0, duration: 0.35, stagger: 0.04, delay: 0.08, ease: "power2.out" }
      );
    }, ref);

    return () => ctx.revert();
  }, []);

  return (
    <div className="fixed inset-x-0 top-5 z-50 flex justify-center px-4 sm:px-6">
      <nav ref={ref} className="island-shell pointer-events-auto">
        {NAV_ITEMS.map((item) => {
          const active =
            item.href === "/"
              ? pathname === item.href
              : pathname === item.href || pathname.startsWith(`${item.href}/`);

          return (
            <Link
              key={item.href}
              href={item.href}
              data-nav-item
              className={active ? "nav-pill nav-pill-active" : "nav-pill"}
            >
              {item.label}
            </Link>
          );
        })}
      </nav>
    </div>
  );
}
