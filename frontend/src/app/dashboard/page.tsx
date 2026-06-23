"use client";

import Link from "next/link";
import { ChevronRight, Plus, ServerOff } from "lucide-react";
import { AppShell } from "@/components/AppShell";
import { AuditLogPanel } from "@/components/AuditLogPanel";
import { useAppContext } from "@/lib/app-context";
import { Server } from "@/lib/api";

function statusClass(status: Server["status"]) {
  if (status === "online") return "status-dot status-dot--online";
  if (status === "offline") return "status-dot status-dot--offline";
  return "status-dot status-dot--unknown";
}

function statusLabel(status: Server["status"]) {
  if (status === "online") return "Online";
  if (status === "offline") return "Offline";
  return "Tidak diketahui";
}

function DashboardContent() {
  const { servers, serversLoading } = useAppContext();
  const online = servers.filter((s) => s.status === "online").length;

  return (
    <div className="h-full overflow-y-auto">
      <div className="mx-auto max-w-6xl px-4 py-6 sm:px-6 sm:py-8">
        <header className="mb-6">
          <h1 className="text-2xl font-bold tracking-tight text-white">Dashboard</h1>
          <p className="mt-1 text-sm text-zinc-500">
            {servers.length} VPS terdaftar · {online} online
          </p>
        </header>

        {serversLoading ? (
          <p className="text-zinc-500">Memuat server...</p>
        ) : servers.length === 0 ? (
          <div className="card flex flex-col items-center justify-center gap-3 px-6 py-16 text-center">
            <ServerOff className="h-10 w-10 text-zinc-600" />
            <p className="text-zinc-400">Belum ada VPS yang ditambahkan.</p>
            <p className="flex items-center gap-1 text-sm text-zinc-500">
              Klik tombol
              <span className="inline-flex items-center gap-1 rounded bg-emerald-600/20 px-1.5 py-0.5 text-xs font-medium text-emerald-400">
                <Plus className="h-3 w-3" /> VPS
              </span>
              di sidebar untuk menambahkan.
            </p>
          </div>
        ) : (
          <div
            className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3"
            data-testid="server-grid"
          >
            {servers.map((srv) => (
              <Link
                key={srv.id}
                href={`/servers/${srv.id}/terminal`}
                className="card group flex flex-col gap-3 p-4 transition-colors hover:border-emerald-600/60 hover:bg-zinc-900/60"
                data-testid={`server-card-${srv.id}`}
              >
                <div className="flex items-start justify-between gap-2">
                  <span className="truncate font-semibold text-white">{srv.label}</span>
                  <ChevronRight className="h-4 w-4 shrink-0 text-zinc-600 transition-transform group-hover:translate-x-0.5 group-hover:text-emerald-400" />
                </div>
                <p className="truncate font-mono text-xs text-zinc-500">
                  {srv.username}@{srv.host}:{srv.port}
                </p>
                <span className="mt-1 flex items-center gap-2 text-xs text-zinc-400">
                  <span className={statusClass(srv.status)} />
                  {statusLabel(srv.status)}
                </span>
              </Link>
            ))}
          </div>
        )}

        <div className="mt-8">
          <AuditLogPanel />
        </div>
      </div>
    </div>
  );
}

export default function DashboardPage() {
  return (
    <AppShell>
      <DashboardContent />
    </AppShell>
  );
}
