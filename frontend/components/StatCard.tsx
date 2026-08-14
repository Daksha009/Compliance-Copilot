const ACCENTS = {
  rose: "bg-violet-200",
  emerald: "bg-violet-300",
  amber: "bg-violet-400",
  indigo: "bg-violet-500",
} as const;

/** Tinted shell for KPIs where semantic impact should read at a glance. */
const IMPACT = {
  /** Open work — exposure until closed */
  attention: {
    shell:
      "rounded-[1.75rem] border border-amber-500/35 bg-gradient-to-br from-amber-950/45 via-amber-950/20 to-[var(--surface)]",
    dot: "bg-amber-400 shadow-[0_0_12px_rgba(251,191,36,0.35)]",
  },
  /** Closed — reduced exposure */
  resolved: {
    shell:
      "rounded-[1.75rem] border border-emerald-500/32 bg-gradient-to-br from-emerald-950/42 via-emerald-950/18 to-[var(--surface)]",
    dot: "bg-emerald-400 shadow-[0_0_12px_rgba(52,211,153,0.3)]",
  },
  /** Contextual / view-only — informational */
  context: {
    shell:
      "rounded-[1.75rem] border border-sky-500/28 bg-gradient-to-br from-sky-950/38 via-sky-950/15 to-[var(--surface)]",
    dot: "bg-sky-400 shadow-[0_0_12px_rgba(56,189,248,0.28)]",
  },
} as const;

export type StatCardImpact = keyof typeof IMPACT;

/** Dashboard-style KPI shells: distinct hue per metric. */
const TINT = {
  pink: {
    shell:
      "rounded-[1.75rem] border border-pink-500/35 bg-gradient-to-br from-pink-950/50 via-pink-950/22 to-[var(--surface)]",
    dot: "bg-pink-400 shadow-[0_0_12px_rgba(244,114,182,0.35)]",
  },
  red: {
    shell:
      "rounded-[1.75rem] border border-red-500/40 bg-gradient-to-br from-red-950/55 via-red-950/25 to-[var(--surface)]",
    dot: "bg-red-400 shadow-[0_0_12px_rgba(248,113,113,0.35)]",
  },
  yellow: {
    shell:
      "rounded-[1.75rem] border border-yellow-500/35 bg-gradient-to-br from-yellow-950/50 via-yellow-950/20 to-[var(--surface)]",
    dot: "bg-yellow-400 shadow-[0_0_12px_rgba(250,204,21,0.32)]",
  },
  green: {
    shell:
      "rounded-[1.75rem] border border-emerald-500/35 bg-gradient-to-br from-emerald-950/50 via-emerald-950/22 to-[var(--surface)]",
    dot: "bg-emerald-400 shadow-[0_0_12px_rgba(52,211,153,0.3)]",
  },
} as const;

export type StatCardTint = keyof typeof TINT;

export function StatCard({
  label,
  value,
  hint,
  accent = "indigo",
  impact,
  tint,
}: {
  label: string;
  value: string | number;
  hint?: string;
  accent?: keyof typeof ACCENTS;
  impact?: StatCardImpact;
  tint?: StatCardTint;
}) {
  const shell = tint ? TINT[tint].shell : impact ? IMPACT[impact].shell : "card";
  const dotClass = tint ? TINT[tint].dot : impact ? IMPACT[impact].dot : ACCENTS[accent];

  return (
    <div className={`${shell} p-4 sm:p-5`}>
      <div className="flex items-start justify-between gap-4">
        <div>
          <div className="text-[0.72rem] uppercase tracking-[0.24em] text-violet-200/80">{label}</div>
          <div className="mt-2.5 text-2xl font-semibold text-white sm:text-3xl">{value}</div>
        </div>
        <span className={`mt-1 h-2.5 w-2.5 shrink-0 rounded-full ${dotClass}`} />
      </div>
      {hint && <div className="mt-1.5 text-sm leading-6 text-violet-100/70">{hint}</div>}
    </div>
  );
}
