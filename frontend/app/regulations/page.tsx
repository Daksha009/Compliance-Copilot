import Link from "next/link";
import { Reveal } from "@/components/Reveal";
import { RegulationListRow } from "@/components/RegulationListRow";
import { StatCard } from "@/components/StatCard";
import { api } from "@/lib/api";

export const metadata = { title: "Regulations · Compliance Copilot" };

export default async function RegulationsPage({
  searchParams,
}: {
  searchParams: { source?: string };
}) {
  const source = (searchParams.source || "").toUpperCase();
  const [data, stats] = await Promise.all([
    api.listRegulations({ limit: 60, source: source || undefined }),
    safeStats(),
  ]);

  const filterLabel =
    source === "RBI" ? "Reserve Bank of India" : source === "SEBI" ? "SEBI" : "All regulators";

  return (
    <div className="space-y-4 pt-2">
      <Reveal className="grid gap-3 xl:grid-cols-[1.35fr_0.88fr]" delay={0.04}>
        <section data-reveal-item className="section-panel flex flex-col justify-between p-5 sm:p-6">
          <div>
            <div className="eyebrow">Register</div>
            <h1 className="mt-2.5 max-w-3xl font-display text-[2.1rem] leading-tight text-white sm:text-[2.65rem]">
              Regulatory publications
            </h1>
            <p className="mt-3 max-w-2xl text-sm leading-7 text-violet-100/75 sm:text-[0.95rem]">
              Authoritative index of circulars and notices on record. Narrow the list by regulator,
              then open an entry for risk context, materiality, and assigned actions.
            </p>
          </div>
        </section>

        <aside data-reveal-item className="section-panel flex flex-col justify-end gap-3 p-5 sm:p-6">
          <p className="text-[0.72rem] font-semibold uppercase tracking-[0.22em] text-violet-200/80">
            Register summary
          </p>
          <div className="grid gap-3 sm:grid-cols-2">
            <StatCard
              label="In current view"
              value={data.items.length}
              hint={filterLabel}
              accent="indigo"
            />
            <StatCard
              label="Total indexed"
              value={stats?.total_regulations ?? "—"}
              hint="All sources, system-wide"
              accent="emerald"
            />
          </div>
        </aside>
      </Reveal>

      <Reveal className="section-panel p-5 sm:p-6" delay={0.08}>
        <div className="flex flex-col gap-5 border-b border-violet-400/15 pb-5 lg:flex-row lg:items-end lg:justify-between">
          <div>
            <div className="eyebrow">Directory</div>
            <h2 className="mt-2.5 font-display text-2xl text-white sm:text-[1.75rem]">
              Publication index
            </h2>
            <p className="mt-1.5 max-w-xl text-sm leading-7 text-violet-100/70">
              Rows are ordered as returned from the register. Use the filter to limit results by
              supervisory body.
            </p>
          </div>

          <nav
            className="flex flex-wrap gap-1.5 rounded-[1.25rem] border border-violet-400/15 bg-[var(--surface-2)]/50 p-1.5"
            aria-label="Filter by regulator"
          >
            <FilterPill label="All" href="/regulations" active={!source} />
            <FilterPill label="RBI" href="/regulations?source=RBI" active={source === "RBI"} />
            <FilterPill label="SEBI" href="/regulations?source=SEBI" active={source === "SEBI"} />
          </nav>
        </div>

        {data.items.length > 0 ? (
          <div className="mt-5 overflow-hidden rounded-[1.35rem] border border-violet-400/15 bg-[var(--surface-2)]/35">
            {data.items.map((reg) => (
              <RegulationListRow key={reg.id} reg={reg} />
            ))}
          </div>
        ) : (
          <div className="mt-5 rounded-[1.25rem] border border-violet-400/15 bg-[var(--surface-2)]/30 px-6 py-12 text-center">
            <p className="text-sm font-medium text-violet-100/85">No records for this filter</p>
            <p className="mx-auto mt-2 max-w-md text-sm leading-relaxed text-violet-100/65">
              Adjust the regulator filter or run a synchronization from the overview to populate
              the register.
            </p>
            <Link
              href="/regulations"
              className="btn-ghost mt-6 inline-flex text-sm"
            >
              Clear filter
            </Link>
          </div>
        )}
      </Reveal>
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

function FilterPill({ label, href, active }: { label: string; href: string; active: boolean }) {
  return (
    <Link
      href={href}
      className={
        active
          ? "nav-pill nav-pill-active px-4 py-2 text-sm"
          : "nav-pill px-4 py-2 text-sm text-violet-100/80 hover:text-white"
      }
    >
      {label}
    </Link>
  );
}
