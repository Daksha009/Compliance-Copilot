import Link from "next/link";
import type { RegulationListItem } from "@/lib/api";
import { RiskBadge, SourceBadge } from "@/components/RiskBadge";
import { formatDate } from "@/lib/format";

/** Formal list row — matches dashboard “Latest publications” pattern. */
export function RegulationListRow({ reg }: { reg: RegulationListItem }) {
  return (
    <Link
      href={`/regulations/${reg.id}`}
      className="grid gap-3 border-b border-violet-400/15 bg-transparent px-4 py-4 transition-colors duration-200 last:border-b-0 hover:bg-white/[0.04] md:grid-cols-[1.2fr_0.7fr_6.5rem]"
    >
      <div className="min-w-0">
        <div className="flex flex-wrap items-center gap-2">
          <SourceBadge source={reg.source} />
          <RiskBadge level={reg.risk_level || undefined} score={reg.risk_score} />
        </div>
        <div className="mt-2 line-clamp-2 text-sm font-medium leading-snug tracking-[0.01em] text-white sm:line-clamp-1 sm:text-[0.95rem]">
          {reg.title}
        </div>
        {reg.summary ? (
          <div className="mt-1 line-clamp-2 text-sm leading-relaxed text-violet-100/65 sm:line-clamp-1">
            {reg.summary}
          </div>
        ) : null}
      </div>

      <div className="flex flex-wrap content-start gap-2 md:justify-start">
        {(reg.affected_areas ?? []).slice(0, 3).map((area) => (
          <span key={area} className="chip">
            {area}
          </span>
        ))}
      </div>

      <div className="text-left text-sm tabular-nums text-violet-100/70 md:text-right">
        {formatDate(reg.published_date || reg.created_at)}
      </div>
    </Link>
  );
}
