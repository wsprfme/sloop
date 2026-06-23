"use client";

import { useCallback, useEffect, useState } from "react";
import { AlertCircle, AlertTriangle, Plus } from "lucide-react";
import { api, ProcessInfo, ServiceInfo, FirewallStatus } from "@/lib/api";
import { cn } from "@/lib/utils";

interface ProcessPanelProps {
  serverId: string;
}

export function ProcessPanel({ serverId }: ProcessPanelProps) {
  const [tab, setTab] = useState<"processes" | "services" | "firewall">("processes");
  const [processes, setProcesses] = useState<ProcessInfo[]>([]);
  const [services, setServices] = useState<ServiceInfo[]>([]);
  const [firewall, setFirewall] = useState<FirewallStatus | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      if (tab === "processes") setProcesses(await api.listProcesses(serverId));
      if (tab === "services") setServices(await api.listServices(serverId));
      if (tab === "firewall") setFirewall(await api.getFirewall(serverId));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal memuat");
    } finally {
      setLoading(false);
    }
  }, [serverId, tab]);

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      setLoading(true);
      setError("");
      try {
        if (tab === "processes") {
          const data = await api.listProcesses(serverId);
          if (!cancelled) setProcesses(data);
        } else if (tab === "services") {
          const data = await api.listServices(serverId);
          if (!cancelled) setServices(data);
        } else {
          const data = await api.getFirewall(serverId);
          if (!cancelled) setFirewall(data);
        }
      } catch (err) {
        if (!cancelled) setError(err instanceof Error ? err.message : "Gagal memuat");
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [serverId, tab]);

  async function handleKill(pid: number) {
    if (!confirm(`Kill process ${pid}?`)) return;
    await api.killProcess(serverId, pid);
    await load();
  }

  async function handleService(name: string, action: string) {
    if (!confirm(`${action} service ${name}?`)) return;
    await api.serviceAction(serverId, name, action);
    await load();
  }

  async function handleAddRule() {
    const port = prompt("Port:");
    if (!port) return;
    const proto = prompt("Protocol (tcp/udp):", "tcp") || "tcp";
    const action = prompt("Action (allow/deny):", "allow") || "allow";
    if (!confirm(`⚠️ Tambah rule: ${action} ${port}/${proto}?`)) return;
    await api.addFirewallRule(serverId, parseInt(port), proto, action);
    await load();
  }

  async function handleDeleteRule(num: number) {
    if (!confirm(`⚠️ Hapus firewall rule #${num}?`)) return;
    await api.deleteFirewallRule(serverId, num);
    await load();
  }

  const tabs = [
    { key: "processes", label: "Processes" },
    { key: "services", label: "Services" },
    { key: "firewall", label: "Firewall" },
  ] as const;

  return (
    <div className="flex h-full flex-col p-4 sm:p-6">
      <div className="mb-4 inline-flex w-fit gap-1 rounded-lg border border-zinc-800 bg-[var(--color-surface)] p-1">
        {tabs.map((t) => (
          <button
            key={t.key}
            onClick={() => setTab(t.key)}
            className={cn(
              "rounded-md px-3 py-1.5 text-sm font-medium transition-colors",
              tab === t.key ? "bg-emerald-600 text-white" : "text-zinc-400 hover:text-white"
            )}
          >
            {t.label}
          </button>
        ))}
      </div>

      {error && (
        <p className="mb-3 flex items-center gap-2 rounded-lg border border-red-900/60 bg-red-950/40 px-3 py-2 text-sm text-red-400">
          <AlertCircle className="h-4 w-4 shrink-0" />
          {error}
        </p>
      )}

      <div className="min-h-0 flex-1 overflow-y-auto">
        {loading ? (
          <p className="text-zinc-500">Memuat...</p>
        ) : tab === "processes" ? (
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>PID</th>
                  <th>User</th>
                  <th>CPU%</th>
                  <th>MEM%</th>
                  <th>Command</th>
                  <th className="text-right">Aksi</th>
                </tr>
              </thead>
              <tbody>
                {processes.map((p) => (
                  <tr key={p.pid}>
                    <td className="font-mono text-zinc-400">{p.pid}</td>
                    <td className="text-zinc-300">{p.user}</td>
                    <td className="text-zinc-400">{p.cpu}</td>
                    <td className="text-zinc-400">{p.memory}</td>
                    <td className="max-w-xs truncate font-mono text-zinc-200">{p.command}</td>
                    <td className="text-right">
                      <button onClick={() => handleKill(p.pid)} className="btn-ghost btn-sm text-red-400 hover:text-red-300">
                        Kill
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : tab === "services" ? (
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>Name</th>
                  <th>State</th>
                  <th className="text-right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {services.map((s) => (
                  <tr key={s.name}>
                    <td className="font-mono text-zinc-200">{s.name}</td>
                    <td>
                      <span
                        className={cn(
                          "badge",
                          s.active === "active"
                            ? "bg-emerald-600/15 text-emerald-400"
                            : "bg-zinc-700/40 text-zinc-400"
                        )}
                      >
                        {s.active}
                      </span>
                    </td>
                    <td>
                      <div className="flex items-center justify-end gap-1">
                        {(["start", "stop", "restart"] as const).map((a) => (
                          <button key={a} onClick={() => handleService(s.name, a)} className="btn-ghost btn-sm text-emerald-400 hover:text-emerald-300">
                            {a}
                          </button>
                        ))}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="space-y-4">
            <p className="flex items-start gap-2 rounded-lg border border-yellow-900/50 bg-yellow-950/30 px-3 py-2 text-sm text-yellow-400">
              <AlertTriangle className="h-4 w-4 shrink-0" />
              Perubahan firewall dapat mengunci akses SSH. Pastikan port 22 tetap terbuka.
            </p>
            <div className="flex items-center justify-between gap-3">
              <p className="text-sm text-zinc-400">
                Status:{" "}
                <span className={cn("badge", firewall?.enabled ? "bg-emerald-600/15 text-emerald-400" : "bg-zinc-700/40 text-zinc-400")}>
                  {firewall?.enabled ? "Active" : "Inactive"}
                </span>
              </p>
              <button onClick={handleAddRule} className="btn-primary btn-sm">
                <Plus className="h-3.5 w-3.5" /> Add Rule
              </button>
            </div>
            <div className="table-wrap">
              <table className="data-table">
                <thead>
                  <tr>
                    <th className="w-12">#</th>
                    <th>Details</th>
                    <th className="text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {(firewall?.rules || []).map((r) => (
                    <tr key={r.number}>
                      <td className="text-zinc-400">{r.number}</td>
                      <td className="font-mono text-zinc-200">{r.details}</td>
                      <td className="text-right">
                        <button onClick={() => handleDeleteRule(r.number)} className="btn-ghost btn-sm text-red-400 hover:text-red-300">
                          Delete
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
