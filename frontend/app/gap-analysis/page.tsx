import { Reveal } from "@/components/Reveal";
import { StatCard } from "@/components/StatCard";
import { api } from "@/lib/api";
import type { GapArea } from "@/lib/api";

export const metadata = { title: "Gap Analysis · Compliance Copilot" };
export const dynamic = "force-dynamic";

export default async function GapAnalysisPage() {
  const [gap, stats] = await Promise.all([
    safeGap(),
    safeStats(),
  ]);

  const areas = gap?.areas ?? [];
  const coveragePct = gap?.coverage_percent ?? 0;
  const totalAreas = gap?.total_areas ?? 0;
  const compliant = gap?.compliant_areas ?? 0;
  const partial = gap?.partial_areas ?? 0;
  const nonCompliant = gap?.non_compliant_areas ?? 0;
  const criticalGaps = gap?.critical_gaps ?? 0;

  return (
    <div className="space-y-4 pt-2">
      <Reveal className="grid gap-3 xl:grid-cols-[1.35fr_0.88fr]" delay={0.04}>
        <section data-reveal-item className="section-panel panel-purple flex flex-col justify-between p-5 sm:p-6">
          <div>
            <div className="eyebrow text-violet-100/80">Analysis</div>
            <h1 className="mt-2.5 max-w-3xl font-display text-[2.1rem] leading-tight text-white sm:text-[2.65rem]">
              Compliance gap analysis
            </h1>
            <p className="mt-3 max-w-2xl text-sm leading-7 text-violet-100/85 sm:text-[0.95rem]">
              Coverage matrix across regulatory domains, identifying compliant areas, partial coverage,
              and open gaps that require remediation. Derived from indexed publications, risk assessments,
              and task completion data.
            </p>
          </div>
        </section>

        <aside data-reveal-item className="section-panel flex flex-col justify-end gap-3 p-5 sm:p-6">
          <p className="text-[0.72rem] font-semibold uppercase tracking-[0.22em] text-violet-200/80">
            Coverage summary
          </p>
          <div className="grid gap-3 sm:grid-cols-2">
            <StatCard
              label="Coverage"
              value={`${Math.round(coveragePct)}%`}
              hint={`${totalAreas} areas tracked`}
              tint="green"
            />
            <StatCard
              label="Critical gaps"
              value={criticalGaps}
              hint="High risk + open tasks"
              tint="red"
            />
          </div>
        </aside>
      </Reveal>

      <Reveal className="grid gap-3 md:grid-cols-2 xl:grid-cols-4" delay={0.08}>
        <div data-reveal-item>
          <StatCard
            label="Compliant"
            value={compliant}
            hint="All tasks completed"
            tint="green"
          />
        </div>
        <div data-reveal-item>
          <StatCard
            label="Partial coverage"
            value={partial}
            hint="Some tasks remaining"
            tint="yellow"
          />
        </div>
        <div data-reveal-item>
          <StatCard
            label="Non-compliant"
            value={nonCompliant}
            hint="Open gaps requiring action"
            tint="red"
          />
        </div>
        <div data-reveal-item>
          <StatCard
            label="Total areas"
            value={totalAreas}
            hint="Regulatory domains tracked"
            tint="pink"
          />
        </div>
      </Reveal>

      <Reveal className="section-panel p-5 sm:p-6" delay={0.12}>
        <section>
          <div data-reveal-item>
            <div className="eyebrow">Matrix</div>
            <h2 className="mt-2.5 font-display text-2xl text-white sm:text-[1.75rem]">
              Coverage by compliance area
            </h2>
            <p className="mt-1.5 max-w-xl text-sm leading-7 text-violet-100/70">
              Each row represents a regulatory domain. Status is computed from regulation risk levels and
              task completion rates across that domain.
            </p>
          </div>

          {areas.length > 0 ? (
            <div className="mt-5 overflow-hidden rounded-[1.35rem] border border-violet-400/15 bg-[var(--surface-2)]/35">
              <div className="hidden grid-cols-12 gap-4 border-b border-violet-400/15 bg-[var(--surface-2)]/45 px-6 py-3.5 text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/80 lg:grid">
                <div className="col-span-3">Area</div>
                <div className="col-span-2">Status</div>
                <div className="col-span-1">Regulations</div>
                <div className="col-span-1">High Risk</div>
                <div className="col-span-2">Tasks</div>
                <div className="col-span-3">Coverage</div>
              </div>

              {areas.map((area) => (
                <GapRow key={area.area} area={area} />
              ))}
            </div>
          ) : (
            <div className="mt-5 rounded-[1.25rem] border border-violet-400/15 bg-[var(--surface-2)]/30 px-6 py-12 text-center">
              <p className="text-sm font-medium text-violet-100/85">No compliance areas identified yet</p>
              <p className="mx-auto mt-2 max-w-md text-sm leading-relaxed text-violet-100/65">
                Run a source synchronization from the dashboard to populate the compliance matrix. Areas
                are derived from AI analysis of ingested regulations.
              </p>
            </div>
          )}
        </section>
      </Reveal>
    </div>
  );
}

function GapRow({ area }: { area: GapArea }) {
  const totalTasks = area.open_tasks + area.completed_tasks;
  const completionPct = totalTasks > 0 ? Math.round((area.completed_tasks / totalTasks) * 100) : 0;

  const statusBadge =
    area.status === "Compliant"
      ? "gap-badge-compliant"
      : area.status === "Partial"
        ? "gap-badge-partial"
        : "gap-badge-non-compliant";

  return (
    <div className="grid grid-cols-1 gap-4 border-b border-violet-400/15 px-5 py-5 transition-colors duration-200 last:border-b-0 hover:bg-white/[0.03] lg:grid-cols-12 lg:items-center lg:px-6">
      <div className="lg:col-span-3">
        <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
          Area
        </div>
        <div className="mt-1 text-sm font-semibold tracking-[0.01em] text-white sm:text-[0.95rem]">
          {area.area}
        </div>
        {area.regulation_titles.length > 0 && (
          <div className="mt-1.5 line-clamp-1 text-xs text-violet-100/50">
            {area.regulation_titles[0]}
          </div>
        )}
      </div>

      <div className="lg:col-span-2">
        <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
          Status
        </div>
        <span className={`badge mt-1 ${statusBadge}`}>
          {area.status}
        </span>
      </div>

      <div className="lg:col-span-1">
        <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
          Regulations
        </div>
        <div className="mt-1 text-sm tabular-nums text-violet-100/90">{area.regulation_count}</div>
      </div>

      <div className="lg:col-span-1">
        <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
          High risk
        </div>
        <div className="mt-1 text-sm tabular-nums text-violet-100/90">
          {area.high_risk_count > 0 ? (
            <span className="text-red-400">{area.high_risk_count}</span>
          ) : (
            <span>0</span>
          )}
        </div>
      </div>

      <div className="lg:col-span-2">
        <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
          Tasks
        </div>
        <div className="mt-1 text-sm text-violet-100/90">
          <span className="tabular-nums">{area.completed_tasks}</span>
          <span className="text-violet-100/50"> / </span>
          <span className="tabular-nums">{totalTasks}</span>
          <span className="ml-1 text-xs text-violet-100/50">completed</span>
        </div>
      </div>

      <div className="lg:col-span-3">
        <div className="text-[0.68rem] font-medium uppercase tracking-[0.22em] text-violet-200/70 lg:hidden">
          Coverage
        </div>
        <div className="mt-1 flex items-center gap-3">
          <div className="h-2 flex-1 overflow-hidden rounded-full bg-violet-950/60">
            <div
              className={`h-full rounded-full transition-all duration-500 ${
                area.status === "Compliant"
                  ? "bg-emerald-400"
                  : area.status === "Partial"
                    ? "bg-yellow-400"
                    : "bg-red-400"
              }`}
              style={{ width: `${completionPct}%` }}
            />
          </div>
          <span className="text-xs tabular-nums text-violet-100/70">{completionPct}%</span>
        </div>
      </div>
    </div>
  );
}

async function safeGap() {
  try {
    return await api.gapAnalysis();
  } catch {
    return null;
  }
}

async function safeStats() {
  try {
    return await api.stats();
  } catch {
    return null;
  }
}
