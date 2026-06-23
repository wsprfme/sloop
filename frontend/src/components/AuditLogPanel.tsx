"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";

export function AuditLogPanel() {
  const [logs, setLogs] = useState<{ id: number; action: string; detail: string; createdAt: string }[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .auditLogs()
      .then(setLogs)
      .catch((err) => setError(err instanceof Error ? err.message : "Gagal memuat"))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <p className="text-sm text-zinc-500">Memuat audit log...</p>;
  if (error) return <p className="text-sm text-red-400">{error}</p>;

  return (
    <div className="card">
      <h2 className="border-b border-zinc-800 px-4 py-3 text-sm font-semibold text-zinc-200">Audit Log</h2>
      {logs.length === 0 ? (
        <p className="px-4 py-6 text-sm text-zinc-500">Belum ada aktivitas tercatat.</p>
      ) : (
        <ul className="max-h-72 divide-y divide-zinc-800 overflow-y-auto">
          {logs.map((log) => (
            <li key={log.id} className="flex items-start justify-between gap-4 px-4 py-2.5 text-sm">
              <div className="min-w-0">
                <span className="font-medium text-emerald-400">{log.action}</span>
                {log.detail && <span className="ml-2 break-words text-zinc-400">{log.detail}</span>}
              </div>
              <time className="shrink-0 text-xs text-zinc-600">
                {new Date(log.createdAt).toLocaleString()}
              </time>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}