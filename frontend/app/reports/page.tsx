import { Reveal } from "@/components/Reveal";
import { StatCard } from "@/components/StatCard";
import { api } from "@/lib/api";

export const metadata = { title: "Reports · Compliance Copilot" };
export const dynamic = "force-dynamic";

export default async function ReportsPage() {
  const [stats, topRisks, gap] = await Promise.all([
    safeStats(),
    safeTopRisks(),
    safeGap(),
  ]);

  const totalRegs = stats?.total_regulations ?? 0;
  const highRisk = stats?.high_risk_count ?? 0;
  const openTasks = stats?.open_tasks ?? 0;
  const completedTasks = stats?.completed_tasks ?? 0;
  const totalTasks = openTasks + completedTasks;
  const completionRate = totalTasks > 0 ? Math.round((completedTasks / totalTasks) * 100) : 0;

  const bySource = stats?.by_source ?? {};
  const byRisk = stats?.by_risk ?? {};
  const rbiCount = bySource["RBI"] ?? 0;
  const sebiCount = bySource["SEBI"] ?? 0;
  const highCount = byRisk["HIGH"] ?? 0;
  const medCount = byRisk["MEDIUM"] ?? 0;
  const lowCount = byRisk["LOW"] ?? 0;
  const totalRisk = highCount + medCount + lowCount;

  const coveragePct = gap?.coverage_percent ?? 0;
  const criticalGaps = gap?.critical_gaps ?? 0;

  const today = new Date().toLocaleDateString("en-IN", {
    year: "numeric",
    month: "long",
    day: "numeric",
  });

  return (
    <div className="space-y-4 pt-2">
      {/* Header */}
      <Reveal className="section-panel panel-purple p-5 sm:p-8" delay={0.04}>
        <div data-reveal-item>
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div>
              <div className="eyebrow text-violet-100/80">Executive Report</div>
              <h1 className="mt-2.5 max-w-3xl font-display text-[2.1rem] leading-tight text-white sm:text-[2.65rem]">
                Compliance posture summary
              </h1>
              <p className="mt-3 max-w-2xl text-sm leading-7 text-violet-100/85 sm:text-[0.95rem]">
                Board-ready overview of the regulatory compliance posture across Indian financial services
                regulations. This report summarizes risk exposure, task completion, and compliance coverage
                derived from AI-analyzed regulatory publications.
              </p>
            </div>
            <div className="shrink-0 rounded-2xl border border-white/15 bg-black/10 px-4 py-3 text-right">
              <div className="text-[0.68rem] uppercase tracking-[0.22em] text-violet-200/70">
                Report date
              </div>
              <div className="mt-1 text-sm font-medium text-white">{today}</div>
            </div>
          </div>
        </div>
      </Reveal>

      {/* Key Metrics Row */}
      <Reveal className="grid gap-3 md:grid-cols-2 xl:grid-cols-4" delay={0.08}>
        <div data-reveal-item>
          <StatCard
            label="Indexed regulations"
            value={totalRegs}
            hint="RBI and SEBI publications"
            tint="pink"
          />
        </div>
        <div data-reveal-item>
          <StatCard
            label="High risk items"
            value={highRisk}
            hint="Require immediate attention"
            tint="red"
          />
        </div>
        <div data-reveal-item>
          <StatCard
            label="Task completion"
            value={`${completionRate}%`}
            hint={`${completedTasks} of ${totalTasks} tasks closed`}
            tint="green"
          />
        </div>
        <div data-reveal-item>
          <StatCard
            label="Coverage"
            value={`${Math.round(coveragePct)}%`}
            hint={`${criticalGaps} critical gap${criticalGaps === 1 ? "" : "s"}`}
            tint="yellow"
          />
        </div>
      </Reveal>

      {/* Executive Summary */}
      <Reveal className="section-panel p-5 sm:p-6" delay={0.1}>
        <section>
          <div data-reveal-item className="eyebrow">Summary</div>
          <h2 data-reveal-item className="mt-2.5 font-display text-2xl text-white sm:text-[1.75rem]">
            Executive summary
          </h2>
          <div data-reveal-item className="mt-5 rounded-[1.35rem] border border-violet-400/15 bg-[var(--surface-2)]/35 p-6">
            <p className="text-sm leading-8 text-violet-100/80">
              As of <strong className="font-medium text-white">{today}</strong>, the compliance register tracks{" "}
              <strong className="font-medium text-white">{totalRegs} regulatory publications</strong> across
              RBI ({rbiCount}) and SEBI ({sebiCount}).{" "}
              {highRisk > 0 ? (
                <>
                  Of these, <strong className="font-medium text-red-300">{highRisk} item{highRisk === 1 ? " is" : "s are"} classified as HIGH risk</strong>,
                  requiring prioritized remediation.{" "}
                </>
              ) : (
                <>No items are currently classified as HIGH risk. </>
              )}
              The task register contains <strong className="font-medium text-white">{totalTasks} action items</strong>,
              of which <strong className="font-medium text-emerald-300">{completedTasks} ({completionRate}%) have been completed</strong>.{" "}
              {openTasks > 0 ? (
                <>
                  <strong className="font-medium text-yellow-300">{openTasks} action{openTasks === 1 ? " remains" : "s remain"} open</strong> and
                  should be reviewed by the responsible owners.{" "}
                </>
              ) : (
                <>All assigned actions have been completed. </>
              )}
              Compliance coverage across identified regulatory domains is{" "}
              <strong className="font-medium text-white">{Math.round(coveragePct)}%</strong>
              {criticalGaps > 0 ? (
                <>, with <strong className="font-medium text-red-300">{criticalGaps} critical gap{criticalGaps === 1 ? "" : "s"}</strong> identified for remediation.</>
              ) : (
                <>.</>
              )}
            </p>
          </div>
        </section>
      </Reveal>

      {/* Risk Distribution + Source Distribution */}
      <Reveal className="grid gap-3 lg:grid-cols-2" delay={0.14}>
        <section data-reveal-item className="section-panel p-5 sm:p-6">
          <div className="eyebrow">Risk</div>
          <h2 className="mt-2.5 font-display text-xl text-white sm:text-[1.35rem]">
            Risk distribution
          </h2>
          <p className="mt-1.5 text-sm text-violet-100/60">
            Breakdown of assessed regulations by risk classification
          </p>

          <div className="mt-5 space-y-4">
            <RiskBar label="HIGH" count={highCount} total={totalRisk} color="bg-red-400" />
            <RiskBar label="MEDIUM" count={medCount} total={totalRisk} color="bg-yellow-400" />
            <RiskBar label="LOW" count={lowCount} total={totalRisk} color="bg-emerald-400" />
          </div>

          {totalRisk === 0 && (
            <div className="mt-4 rounded-xl border border-violet-400/15 bg-[var(--surface-2)]/30 px-4 py-6 text-center text-sm text-violet-100/60">
              No risk assessments recorded yet.
            </div>
          )}
        </section>

        <section data-reveal-item className="section-panel p-5 sm:p-6">
          <div className="eyebrow">Sources</div>
          <h2 className="mt-2.5 font-display text-xl text-white sm:text-[1.35rem]">
            Source distribution
          </h2>
          <p className="mt-1.5 text-sm text-violet-100/60">
            Publications indexed by regulatory body
          </p>

          <div className="mt-5 space-y-4">
            <SourceBar label="Reserve Bank of India (RBI)" count={rbiCount} total={totalRegs} color="bg-sky-400" />
            <SourceBar label="Securities and Exchange Board (SEBI)" count={sebiCount} total={totalRegs} color="bg-indigo-400" />
          </div>

          {totalRegs === 0 && (
            <div className="mt-4 rounded-xl border border-violet-400/15 bg-[var(--surface-2)]/30 px-4 py-6 text-center text-sm text-violet-100/60">
              No publications indexed yet.
            </div>
          )}
        </section>
      </Reveal>

      {/* Task Completion */}
      <Reveal className="section-panel p-5 sm:p-6" delay={0.16}>
        <section>
          <div data-reveal-item className="eyebrow">Progress</div>
          <h2 data-reveal-item className="mt-2.5 font-display text-2xl text-white sm:text-[1.75rem]">
            Task completion rate
          </h2>

          <div data-reveal-item className="mt-6 grid gap-4 md:grid-cols-3">
            <div className="card p-5">
              <div className="text-[0.72rem] uppercase tracking-[0.24em] text-violet-200/80">Pending</div>
              <div className="mt-3 text-3xl font-semibold text-yellow-400">
                {totalTasks - completedTasks - (stats ? Math.max(0, openTasks - (totalTasks - completedTasks)) : 0)}
              </div>
              <div className="mt-1 text-sm text-violet-100/60">Awaiting assignment</div>
            </div>
            <div className="card p-5">
              <div className="text-[0.72rem] uppercase tracking-[0.24em] text-violet-200/80">In progress</div>
              <div className="mt-3 text-3xl font-semibold text-sky-400">
                {openTasks}
              </div>
              <div className="mt-1 text-sm text-violet-100/60">Active workstreams</div>
            </div>
            <div className="card p-5">
              <div className="text-[0.72rem] uppercase tracking-[0.24em] text-violet-200/80">Completed</div>
              <div className="mt-3 text-3xl font-semibold text-emerald-400">
                {completedTasks}
              </div>
              <div className="mt-1 text-sm text-violet-100/60">Closed in register</div>
            </div>
          </div>

          <div data-reveal-item className="mt-5">
            <div className="flex items-center justify-between text-sm text-violet-100/70">
              <span>Overall completion</span>
              <span className="tabular-nums font-medium text-white">{completionRate}%</span>
            </div>
            <div className="mt-2 h-3 overflow-hidden rounded-full bg-violet-950/60">
              <div
                className="h-full rounded-full bg-gradient-to-r from-emerald-500 to-emerald-400 transition-all duration-700"
                style={{ width: `${completionRate}%` }}
              />
            </div>
          </div>
        </section>
      </Reveal>

      {/* Top Risks */}
      {(topRisks ?? []).length > 0 && (
        <Reveal className="section-panel p-5 sm:p-6" delay={0.18}>
          <section>
            <div data-reveal-item className="eyebrow">Watchlist</div>
            <h2 data-reveal-item className="mt-2.5 font-display text-2xl text-white sm:text-[1.75rem]">
              Highest risk items
            </h2>
            <p data-reveal-item className="mt-1.5 text-sm text-violet-100/60">
              Top-scoring regulations requiring executive attention
            </p>

            <div className="mt-5 space-y-3">
              {(topRisks ?? []).slice(0, 5).map((item, i) => (
                <div key={item.id} data-reveal-item className="card p-5 transition-colors duration-200 hover:bg-[var(--surface-2)]">
                  <div className="flex items-start justify-between gap-4">
                    <div className="flex items-start gap-4">
                      <div className="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-red-500/20 text-sm font-bold text-red-300">
                        {i + 1}
                      </div>
                      <div>
                        <div className="text-sm font-semibold text-white">{item.title}</div>
                        <div className="mt-1 flex flex-wrap items-center gap-2 text-xs text-violet-100/60">
                          <span className="rounded-full border border-violet-400/20 px-2 py-0.5 uppercase tracking-[0.18em]">
                            {item.source}
                          </span>
                          {(item.affected_areas ?? []).slice(0, 3).map((area) => (
                            <span key={area} className="chip">{area}</span>
                          ))}
                        </div>
                      </div>
                    </div>
                    <div className="shrink-0 text-right">
                      <div className="text-2xl font-bold text-red-300">{item.risk_score}</div>
                      <div className="text-[0.65rem] uppercase tracking-[0.2em] text-red-400/80">
                        {item.risk_level}
                      </div>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </section>
        </Reveal>
      )}

      {/* Report Footer */}
      <Reveal delay={0.2}>
        <div data-reveal-item className="rounded-[1.25rem] border border-violet-400/10 bg-[var(--surface)]/50 px-6 py-5 text-center">
          <p className="text-xs text-violet-100/50">
            This report was auto-generated by Compliance Copilot · AI-powered regulatory intelligence ·{" "}
            {today}
          </p>
        </div>
      </Reveal>
    </div>
  );
}

function RiskBar({ label, count, total, color }: { label: string; count: number; total: number; color: string }) {
  const pct = total > 0 ? Math.round((count / total) * 100) : 0;
  return (
    <div>
      <div className="flex items-center justify-between text-sm">
        <span className="font-medium text-violet-100/85">{label}</span>
        <span className="tabular-nums text-violet-100/60">{count} ({pct}%)</span>
      </div>
      <div className="mt-1.5 h-2.5 overflow-hidden rounded-full bg-violet-950/60">
        <div
          className={`h-full rounded-full ${color} transition-all duration-500`}
          style={{ width: `${pct}%` }}
        />
      </div>
    </div>
  );
}

function SourceBar({ label, count, total, color }: { label: string; count: number; total: number; color: string }) {
  const pct = total > 0 ? Math.round((count / total) * 100) : 0;
  return (
    <div>
      <div className="flex items-center justify-between text-sm">
        <span className="font-medium text-violet-100/85">{label}</span>
        <span className="tabular-nums text-violet-100/60">{count} ({pct}%)</span>
      </div>
      <div className="mt-1.5 h-2.5 overflow-hidden rounded-full bg-violet-950/60">
        <div
          className={`h-full rounded-full ${color} transition-all duration-500`}
          style={{ width: `${pct}%` }}
        />
      </div>
    </div>
  );
}

async function safeStats() {
  try {
    return await api.stats();
  } catch {
    return null;
  }
}

async function safeTopRisks() {
  try {
    const data = await api.topRisks(5);
    return data.items;
  } catch {
    return null;
  }
}

async function safeGap() {
  try {
    return await api.gapAnalysis();
  } catch {
    return null;
  }
}
