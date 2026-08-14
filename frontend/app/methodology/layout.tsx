import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Methodology · Compliance Copilot",
  description:
    "Solution methodology, technology decisions, Agile delivery model, and consulting competency mapping for the Compliance Copilot platform.",
};

export default function MethodologyLayout({ children }: { children: React.ReactNode }) {
  return <>{children}</>;
}
