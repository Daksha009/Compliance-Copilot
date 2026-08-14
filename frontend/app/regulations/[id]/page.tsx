import Link from "next/link";
import { notFound } from "next/navigation";
import { Reveal } from "@/components/Reveal";
import { RiskBadge, SourceBadge } from "@/components/RiskBadge";
import { api } from "@/lib/api";
import { formatDate, daysUntil } from "@/lib/format";

export const dynamic = "force-dynamic";

export default async function RegulationDetailPage({ params }: { params: { id: string } }) {
  const id = params?.id?.trim();
  if (!id || !/^\d+$/.test(id)) {
    notFound();
  }

  let reg;
  try {
    reg = await api.getRegulation(id);
  } catch {
    notFound();
  }

  if (!reg) notFound();

  const risk = reg.risk;
  const affectedAreas = reg.affected_areas ?? [];
  const tasks = reg.tasks ?? [];

  return (
    <div className="space-y-8 pt-2">
      <Link
        href="/regulations"
        className="inline-flex items-center gap-2 rounded-full border border-violet-400/20 px-4 py-2 text-sm text-violet-100/78 transition-colors duration-200 hover:text-white"
        style={{ backgroundColor: "var(--surface-2)" }}
      >
        <span aria-hidden="true">←</span>
        Back to register
      </Link>

      <Reveal className="grid gap-4 xl:grid-cols-[1.2fr_0.8fr]" delay={0.04}>
        <header data-reveal-item className="section-panel panel-purple">
          <div className="flex flex-wrap items-center gap-2">
            <SourceBadge source={reg.source} />
            <RiskBadge level={risk?.risk_level} score={risk?.risk_score} />
            <span className="rounded-full border border-white/20 px-3 py-1 text-xs uppercase tracking-[0.2em] text-violet-100/85">
              Published {formatDate(reg.published_date)}
            </span>
          </div>

          <h1 className="mt-5 max-w-4xl font-display text-4xl leading-tight text-white sm:text-5xl">
            {reg.title}
          </h1>

          {reg.summary && (
            <p className="mt-5 max-w-3xl text-base leading-8 text-violet-100/85">{reg.summary}</p>
          )}

          {affectedAreas.length > 0 && (
            <div className="mt-6 flex flex-wrap gap-2">
              {affectedAreas.map((area) => (
                <span
                  key={area}
                  className="chip"
                  style={{ backgroundColor: "rgba(255,255,255,0.14)", borderColor: "rgba(255,255,255,0.2)" }}
                >
                  {area}
                </span>
              ))}
            </div>
          )}

          <div className="mt-8">
            <a
              href={reg.url}
              target="_blank"
              rel="noreferrer"
              className="btn-ghost"
              style={{ backgroundColor: "rgba(0,0,0,0.14)", borderColor: "rgba(255,255,255,0.2)" }}
            >
              View source circular ↗
            </a>
          </div>
        </header>

        <div className="grid gap-4">
          <div data-reveal-item className="card p-5">
            <div className="text-[0.72rem] uppercase tracking-[0.24em] text-violet-200/80">Analysis status</div>
            <div className="mt-3 text-2xl font-semibold text-white">{reg.ai_processed ? "Completed" : "Pending"}</div>
            <div className="mt-2 text-sm text-violet-100/70">
              {tasks.length} recommended task{tasks.length === 1 ? "" : "s"}
            </div>
          </div>
          <div data-reveal-item className="card p-5">
            <div className="text-[0.72rem] uppercase tracking-[0.24em] text-violet-200/80">Risk posture</div>
            <div className="mt-3 text-2xl font-semibold text-white">
              {risk ? `${risk.risk_score}/100` : "Unscored"}
            </div>
            <div className="mt-2 text-sm text-violet-100/70">
              {risk?.risk_level ? `${risk.risk_level} priority` : "Awaiting analysis"}
            </div>
          </div>
        </div>
      </Reveal>

      {risk && (
        <Reveal className="section-panel" delay={0.08}>
          <section>
            <div data-reveal-item className="eyebrow">Risk</div>
            <h2 data-reveal-item className="mt-3 font-display text-3xl text-white">
              Risk assessment
            </h2>

            <div className="mt-6 grid gap-4 md:grid-cols-2 xl:grid-cols-4">
              <div data-reveal-item>
                <FactorCard label="Risk score" value={`${risk.risk_score}/100`} />
              </div>
              <div data-reveal-item>
                <FactorCard label="Impact" value={`${risk.impact_factor}/10`} />
              </div>
              <div data-reveal-item>
                <FactorCard label="Urgency" value={`${risk.urgency_factor}/10`} />
              </div>
              <div data-reveal-item>
                <FactorCard label="Penalty" value={`${risk.penalty_factor}/10`} />
              </div>
            </div>

            {risk.rationale && (
              <div data-reveal-item className="card mt-4 p-5">
                <div className="text-[0.72rem] uppercase tracking-[0.24em] text-violet-200/80">Rationale</div>
                <p className="mt-3 text-sm leading-7 text-violet-100/76">{risk.rationale}</p>
              </div>
            )}
          </section>
        </Reveal>
      )}

      <Reveal className="section-panel" delay={0.12}>
        <section>
          <div data-reveal-item className="eyebrow">Tasks</div>
          <h2 data-reveal-item className="mt-3 font-display text-3xl text-white">
            Action items
          </h2>

          <div className="mt-6 space-y-4">
            {tasks.length === 0 && (
              <div data-reveal-item className="card p-6 text-sm text-violet-100/70">
                No tasks generated yet.
              </div>
            )}

            {tasks.map((task) => {
              const days = daysUntil(task.deadline);

              return (
                <div key={task.id} data-reveal-item className="card p-5">
                  <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
                    <div>
                      <div className="text-lg font-semibold text-white">{task.title}</div>
                      <div className="mt-2 text-sm leading-7 text-violet-100/72">{task.description}</div>
                    </div>
                    <StatusChip status={task.status} />
                  </div>

                  <div className="mt-4 flex flex-wrap items-center gap-3 text-xs uppercase tracking-[0.18em] text-violet-100/60">
                    <span>
                      Owner <span className="ml-1 text-white">{task.owner}</span>
                    </span>
                    <span>•</span>
                    <span>
                      Due <span className="ml-1 text-white">{formatDate(task.deadline)}</span>
                    </span>
                    {typeof days === "number" && (
                      <>
                        <span>•</span>
                        <span className="text-violet-200/85">
                          {days < 0 ? `${Math.abs(days)}d overdue` : `${days}d left`}
                        </span>
                      </>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        </section>
      </Reveal>
    </div>
  );
}

function FactorCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="card p-5">
      <div className="text-[0.72rem] uppercase tracking-[0.24em] text-violet-200/80">{label}</div>
      <div className="mt-3 text-3xl font-semibold text-white">{value}</div>
    </div>
  );
}

function StatusChip({ status }: { status: string }) {
  const cls =
    status === "COMPLETED"
      ? "badge-low"
      : status === "IN_PROGRESS"
      ? "badge-medium"
      : "badge-muted";

  const label = (status || "PENDING").replaceAll("_", " ");
  return <span className={`badge ${cls}`}>{label}</span>;
}
