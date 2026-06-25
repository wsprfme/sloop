"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Copy, KeyRound, LayoutDashboard, Pencil, Plus, Trash2 } from "lucide-react";
import { Server } from "@/lib/api";
import { cn } from "@/lib/utils";

interface SidebarProps {
  servers: Server[];
  onAddServer: () => void;
  onEditServer: (server: Server) => void;
  onDeleteServer: (server: Server) => void;
  onDuplicateServer: (server: Server) => void;
  onManageCredentials: () => void;
  onNavigate?: () => void;
  mobileHeader?: React.ReactNode;
}

function statusClass(status: Server["status"]) {
  if (status === "online") return "status-dot status-dot--online";
  if (status === "offline") return "status-dot status-dot--offline";
  return "status-dot status-dot--unknown";
}

export function Sidebar({
  servers,
  onAddServer,
  onEditServer,
  onDeleteServer,
  onDuplicateServer,
  onManageCredentials,
  onNavigate,
  mobileHeader,
}: SidebarProps) {
  const pathname = usePathname();
  const onDashboard = pathname === "/dashboard";

  return (
    <aside className="flex h-full w-full flex-col border-r border-zinc-800 bg-[var(--color-surface)]">
      <div className="flex items-center justify-between gap-2 border-b border-zinc-800 px-4 py-3.5">
        <span className="text-sm font-semibold uppercase tracking-wider text-zinc-500">Server</span>
        <div className="flex items-center gap-1">
          <button onClick={onManageCredentials} className="btn-ghost btn-sm" title="Credentials">
            <KeyRound className="h-3.5 w-3.5" />
          </button>
          <button onClick={onAddServer} className="btn-primary btn-sm">
            <Plus className="h-3.5 w-3.5" />
            VPS
          </button>
          {mobileHeader}
        </div>
      </div>

      <nav className="flex-1 space-y-1 overflow-y-auto p-2">
        <Link
          href="/dashboard"
          onClick={onNavigate}
          className={cn(
            "flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
            onDashboard
              ? "bg-emerald-600/15 text-emerald-400"
              : "text-zinc-400 hover:bg-zinc-800/60 hover:text-white"
          )}
        >
          <LayoutDashboard className="h-4 w-4 shrink-0" />
          Dashboard
        </Link>

        {servers.length === 0 && (
          <p className="px-3 py-2 text-sm leading-relaxed text-zinc-500">
            Belum ada VPS. Tambahkan satu untuk mulai.
          </p>
        )}

        {servers.map((srv, i) => {
          const active = pathname.includes(srv.id);
          const group = srv.group ?? "";
          const prevGroup = i > 0 ? servers[i - 1].group ?? "" : null;
          const showHeader = group !== "" && group !== prevGroup;
          return (
            <div key={srv.id}>
              {showHeader && (
                <p className="px-3 pb-1 pt-4 text-[11px] font-medium uppercase tracking-wider text-zinc-600">
                  {group}
                </p>
              )}
              <div
                className={cn(
                  "group flex items-center rounded-lg transition-colors",
                  active ? "bg-zinc-800" : "hover:bg-zinc-800/50"
                )}
              >
                <Link
                  href={`/servers/${srv.id}/terminal`}
                  onClick={onNavigate}
                  className={cn(
                    "flex min-w-0 flex-1 items-center gap-2.5 px-3 py-2 text-sm transition-colors",
                    active ? "text-white" : "text-zinc-400 group-hover:text-white"
                  )}
                >
                  <span className={statusClass(srv.status)} />
                  <span className="truncate">{srv.label}</span>
                </Link>
                <div className="flex shrink-0 items-center gap-0.5 pr-1.5 opacity-100 transition-opacity md:opacity-0 md:group-hover:opacity-100">
                  <button
                    onClick={() => onDuplicateServer(srv)}
                    className="rounded-md p-1.5 text-zinc-500 hover:bg-zinc-700 hover:text-white"
                    title="Duplicate"
                    aria-label="Duplicate VPS"
                  >
                    <Copy className="h-3.5 w-3.5" />
                  </button>
                  <button
                    onClick={() => onEditServer(srv)}
                    className="rounded-md p-1.5 text-zinc-500 hover:bg-zinc-700 hover:text-white"
                    title="Edit"
                    aria-label="Edit VPS"
                  >
                    <Pencil className="h-3.5 w-3.5" />
                  </button>
                  <button
                    onClick={() => onDeleteServer(srv)}
                    className="rounded-md p-1.5 text-zinc-500 hover:bg-red-900/60 hover:text-red-300"
                    title="Hapus"
                    aria-label="Hapus VPS"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
            </div>
          );
        })}
      </nav>
    </aside>
  );
}
