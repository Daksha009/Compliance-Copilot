import Link from "next/link";
import type { RegulationListItem } from "@/lib/api";

export function RiskHeatmap({ items }: { items: RegulationListItem[] }) {
  if (items.length === 0) {
    return (
      <div className="card p-6 text-sm text-violet-100/70">
        No risk-scored regulations yet. Run ingestion to populate.
      </div>
    );
  }

  return (
    <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
      {items.map((item, index) => (
        <Link
          key={item.id}
          href={`/regulations/${item.id}`}
          className={index === 0 ? "card card-hover p-6 panel-purple md:col-span-2" : "card card-hover p-5"}
        >
          <div className="flex items-start justify-between gap-4">
            <div>
              <div className={index === 0 ? "text-[0.68rem] uppercase tracking-[0.24em] text-violet-200/90" : "text-[0.68rem] uppercase tracking-[0.24em] text-violet-200/75"}>
                {item.source}
              </div>
              <div className="mt-3 text-3xl font-semibold text-white">{item.risk_score ?? "--"}</div>
            </div>
            <div className={index === 0 ? "text-[0.68rem] uppercase tracking-[0.2em] text-violet-100" : "text-[0.68rem] uppercase tracking-[0.2em] text-violet-200/75"}>
              {item.risk_level ?? "LOW"}
            </div>
          </div>

          <div className="mt-5 line-clamp-3 text-base leading-7 text-white">{item.title}</div>

          {(item.affected_areas ?? []).length > 0 && (
            <div className="mt-5 flex flex-wrap gap-2">
              {(item.affected_areas ?? []).slice(0, 3).map((area) => (
                <span
                  key={area}
                  className="chip"
                  style={index === 0 ? { backgroundColor: "rgba(255,255,255,0.14)", borderColor: "rgba(255,255,255,0.2)" } : undefined}
                >
                  {area}
                </span>
              ))}
            </div>
          )}
        </Link>
      ))}
    </div>
  );
}
