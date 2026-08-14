import { api } from "@/lib/api";
import { IngestButton } from "@/components/IngestButton";
import { RegulationListRow } from "@/components/RegulationListRow";
import { Reveal } from "@/components/Reveal";
import { RiskRegisterTicker } from "@/components/RiskRegisterTicker";
import { StatCard } from "@/components/StatCard";
import Link from "next/link";

export default async function DashboardPage() {
  const [stats, topRisks, recent] = await Promise.all([
    safe(() => api.stats()),
    safe(() => api.topRisks(12)),
    safe(() => api.listRegulations({ limit: 6 })),
  ]);

  if (!stats) {
    return (
      <Reveal>
        <OfflineBanner />
      </Reveal>
    );
  }

  return (
    <div className="space-y-4 pt-2">
      <Reveal className="grid gap-3 xl:grid-cols-[1.45fr_0.82fr]" delay={0.04}>
        <section data-reveal-item className="section-panel panel-purple flex h-full flex-col justify-between p-5 sm:p-6">
          <div>
            <div className="eyebrow text-violet-100/80">Overview</div>
            <h1 className="mt-2.5 max-w-3xl font-display text-[2.2rem] leading-tight text-white sm:text-[2.9rem]">
              Regulatory intelligence and control
            </h1>
            <p className="mt-3 max-w-2xl text-sm leading-7 text-violet-100/85 sm:text-[0.95rem]">
              Consolidated visibility across RBI and SEBI publications: risk-ranked priorities,
              structured action items, and a single place to review exceptions and ownership.
            </p>
          </div>
          <div className="mt-5">
            <IngestButton />
          </div>
        </section>

        <aside data-reveal-item className="section-panel flex flex-col p-4 sm:p-5">
          <div className="shrink-0 border-b border-violet-400/15 pb-3">
            <div className="eyebrow">Risk register</div>
            <h2 className="mt-1.5 font-display text-xl text-white sm:text-[1.35rem]">Watchlist</h2>
          </div>
          <div className="mt-3 min-h-0">
            {(topRisks?.items ?? []).length > 0 ? (
              <RiskRegisterTicker items={topRisks?.items ?? []} />
            ) : (
              <div className="rounded-[1.1rem] border border-violet-400/15 bg-[var(--surface-2)]/35 px-4 py-8 text-center text-sm text-violet-100/70">
                No scored items yet. Synchronize sources to populate the register.
              </div>
            )}
          </div>
        </aside>
      </Reveal>

      <Reveal className="grid gap-3 md:grid-cols-2 xl:grid-cols-4" delay={0.1}>
        <div data-reveal-item>
          <StatCard
            label="Indexed publications"
            value={stats.total_regulations}
            hint="Circulars and notices in scope"
            tint="pink"
          />
        </div>
        <div data-reveal-item>
          <StatCard
            label="Elevated exposure"
            value={stats.high_risk_count}
            hint="High materiality per policy"
            tint="red"
          />
        </div>
        <div data-reveal-item>
          <StatCard
            label="Outstanding actions"
            value={stats.open_tasks}
            hint="Assigned, not yet closed"
            tint="yellow"
          />
        </div>
        <div data-reveal-item>
          <StatCard
            label="Closed actions"
            value={stats.completed_tasks}
            hint="Completed in the register"
            tint="green"
          />
        </div>
      </Reveal>

      <Reveal className="section-panel p-5 sm:p-6" delay={0.14}>
        <section>
          <div data-reveal-item>
            <SectionTitle
              title="Latest publications"
              subtitle="Most recently indexed or updated items across RBI and SEBI."
            />
          </div>
          {(recent?.items ?? []).length > 0 ? (
            <div className="mt-4 overflow-hidden rounded-[1.35rem] border border-violet-400/15 bg-[var(--surface-2)]/35">
              {(recent?.items ?? []).map((reg) => (
                <RegulationListRow key={reg.id} reg={reg} />
              ))}
            </div>
          ) : (
            <div data-reveal-item className="mt-5">
              <EmptyState />
            </div>
          )}
        </section>
      </Reveal>
    </div>
  );
}

async function safe<T>(fn: () => Promise<T>): Promise<T | null> {
  try {
    return await fn();
  } catch {
    return null;
  }
}

function SectionTitle({ title, subtitle }: { title: string; subtitle: string }) {
  return (
    <div>
      <div className="eyebrow">Activity</div>
      <h2 className="mt-2.5 font-display text-3xl text-white sm:text-[2rem]">{title}</h2>
      <p className="mt-1.5 max-w-2xl text-sm leading-7 text-violet-100/70">{subtitle}</p>
    </div>
  );
}

function EmptyState() {
  return (
    <div className="card p-8 text-center text-sm leading-relaxed text-violet-100/70">
      The register has no publications yet. Use <strong className="font-medium text-violet-100/85">Synchronize sources</strong>{" "}
      above to load and assess the regulatory feed.
    </div>
  );
}

function OfflineBanner() {
  return (
    <div className="section-panel">
      <div className="eyebrow">System status</div>
      <h2 className="mt-3 font-display text-3xl text-white">Application programming interface unavailable</h2>
      <p className="mt-3 text-sm leading-7 text-violet-100/70">
        Confirm the Compliance Copilot API is running and that the frontend is configured for{" "}
        <code className="rounded-full border border-violet-300/20 px-3 py-1 text-violet-100">
          {process.env.NEXT_PUBLIC_API_BASE}
        </code>
        .
      </p>
    </div>
  );
}
