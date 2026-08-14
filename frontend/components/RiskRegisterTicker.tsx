"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { RiskBadge, SourceBadge } from "@/components/RiskBadge";
import type { RegulationListItem } from "@/lib/api";

export function RiskRegisterTicker({ items }: { items: RegulationListItem[] }) {
  const [reduceMotion, setReduceMotion] = useState(false);

  useEffect(() => {
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    setReduceMotion(mq.matches);
    const onChange = () => setReduceMotion(mq.matches);
    mq.addEventListener("change", onChange);
    return () => mq.removeEventListener("change", onChange);
  }, []);

  if (items.length === 0) return null;

  const durationSec = Math.max(items.length * 3.2, 18);

  if (reduceMotion) {
    return (
      <div className="risk-register-ticker-static overflow-y-auto rounded-[1.1rem] border border-violet-400/15 bg-[var(--surface-2)]/40">
        {items.map((reg, index) => (
          <TickerRow key={reg.id} reg={reg} rank={index + 1} />
        ))}
      </div>
    );
  }

  return (
    <div className="risk-register-ticker-viewport">
      <div
        className="risk-register-ticker-track flex flex-col"
        style={{ animationDuration: `${durationSec}s` }}
      >
        {items.map((reg, index) => (
          <TickerRow key={`t1-${reg.id}`} reg={reg} rank={index + 1} />
        ))}
        {items.map((reg, index) => (
          <TickerRow key={`t2-${reg.id}`} reg={reg} rank={index + 1} />
        ))}
      </div>
    </div>
  );
}

function TickerRow({ reg, rank }: { reg: RegulationListItem; rank: number }) {
  return (
    <Link
      href={`/regulations/${reg.id}`}
      className="flex shrink-0 items-center gap-2.5 border-b border-violet-400/10 px-3 py-2 transition-colors hover:bg-white/[0.04] md:gap-3 md:px-3.5"
    >
      <span className="w-6 shrink-0 font-mono text-[0.65rem] font-semibold tabular-nums text-violet-200/75">
        {String(rank).padStart(2, "0")}
      </span>
      <div className="flex min-w-0 flex-1 items-center gap-2">
        <span className="shrink-0">
          <SourceBadge source={reg.source} />
        </span>
        <span className="shrink-0">
          <RiskBadge level={reg.risk_level || undefined} score={reg.risk_score} />
        </span>
        <span className="min-w-0 truncate text-[0.8125rem] font-medium leading-snug text-white">
          {reg.title}
        </span>
      </div>
    </Link>
  );
}
