"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Activity, FolderOpen, type LucideIcon, SquareTerminal, ListTree } from "lucide-react";
import { cn } from "@/lib/utils";

const tabs: { href: string; label: string; icon: LucideIcon }[] = [
  { href: "terminal", label: "Terminal", icon: SquareTerminal },
  { href: "files", label: "Files", icon: FolderOpen },
  { href: "metrics", label: "Metrics", icon: Activity },
  { href: "processes", label: "Processes", icon: ListTree },
];

export function ServerNav({ serverId }: { serverId: string }) {
  const pathname = usePathname();
  return (
    <nav className="flex gap-1 overflow-x-auto border-b border-zinc-800 bg-[var(--color-surface)] px-2 sm:px-4">
      {tabs.map((t) => {
        const href = `/servers/${serverId}/${t.href}`;
        const active = pathname.endsWith(t.href);
        const Icon = t.icon;
        return (
          <Link
            key={t.href}
            href={href}
            className={cn(
              "flex items-center gap-2 whitespace-nowrap border-b-2 px-3 py-2.5 text-sm font-medium transition-colors sm:px-4",
              active
                ? "border-emerald-500 text-white"
                : "border-transparent text-zinc-500 hover:text-zinc-200"
            )}
          >
            <Icon className="h-4 w-4" />
            {t.label}
          </Link>
        );
      })}
    </nav>
  );
}
