"use client";

import { useEffect, useState } from "react";
import { LineChart, Line, XAxis, YAxis, Tooltip, ResponsiveContainer, CartesianGrid } from "recharts";
import { api, Metrics } from "@/lib/api";

interface MetricsChartsProps {
  serverId: string;
}

interface DataPoint {
  time: string;
  cpu: number;
  memory: number;
}

export function MetricsCharts({ serverId }: MetricsChartsProps) {
  const [metrics, setMetrics] = useState<Metrics | null>(null);
  const [history, setHistory] = useState<DataPoint[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let mounted = true;
    const poll = async () => {
      try {
        const m = await api.getMetrics(serverId);
        if (!mounted) return;
        setMetrics(m);
        setError("");
        setLoading(false);
        const point: DataPoint = {
          time: new Date().toLocaleTimeString(),
          cpu: Math.round(m.cpuPercent * 10) / 10,
          memory: Math.round(m.memoryPercent * 10) / 10,
        };
        setHistory((h) => [...h.slice(-59), point]);
      } catch (err) {
        if (mounted) {
          setError(err instanceof Error ? err.message : "Gagal memuat metrics");
          setLoading(false);
        }
      }
    };
    poll();
    const id = setInterval(poll, 5000);
    return () => {
      mounted = false;
      clearInterval(id);
    };
  }, [serverId]);

  if (loading) return <p className="p-4 text-zinc-500">Memuat metrics...</p>;
  if (error) return <p className="p-4 text-red-400">{error}</p>;
  if (!metrics) return null;

  return (
    <div className="h-full overflow-y-auto">
      <div className="mx-auto max-w-6xl space-y-6 p-4 sm:p-6">
        <div className="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4">
          <StatCard label="CPU" value={`${metrics.cpuPercent.toFixed(1)}%`} />
          <StatCard label="Memory" value={`${metrics.memoryPercent.toFixed(1)}%`} />
          <StatCard label="Load Avg" value={metrics.loadAvg?.map((l) => l.toFixed(2)).join(" / ") || "-"} />
          <StatCard label="Uptime" value={formatUptime(metrics.uptimeSeconds)} />
        </div>

        <div className="card h-72 p-4">
          <h3 className="mb-3 text-sm font-medium text-zinc-300">CPU &amp; Memory (5 menit)</h3>
          <ResponsiveContainer width="100%" height="88%">
            <LineChart data={history}>
              <CartesianGrid strokeDasharray="3 3" stroke="#27272a" />
              <XAxis dataKey="time" stroke="#71717a" fontSize={10} />
              <YAxis stroke="#71717a" fontSize={10} domain={[0, 100]} />
              <Tooltip contentStyle={{ background: "#18181b", border: "1px solid #3f3f46", borderRadius: 8 }} />
              <Line type="monotone" dataKey="cpu" stroke="#10b981" dot={false} name="CPU %" strokeWidth={2} />
              <Line type="monotone" dataKey="memory" stroke="#3b82f6" dot={false} name="Memory %" strokeWidth={2} />
            </LineChart>
          </ResponsiveContainer>
        </div>

        <div>
          <h3 className="mb-2 text-sm font-medium text-zinc-300">Disk</h3>
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>Mount</th>
                  <th>Used</th>
                  <th>Total</th>
                  <th className="w-32">Usage</th>
                </tr>
              </thead>
              <tbody>
                {(metrics.disk || []).map((d) => (
                  <tr key={d.mount}>
                    <td className="font-mono text-zinc-200">{d.mount}</td>
                    <td className="text-zinc-400">{formatBytes(d.used)}</td>
                    <td className="text-zinc-400">{formatBytes(d.total)}</td>
                    <td>
                      <div className="flex items-center gap-2">
                        <div className="h-1.5 w-16 overflow-hidden rounded-full bg-zinc-800">
                          <div
                            className={`h-full rounded-full ${d.percent >= 90 ? "bg-red-500" : d.percent >= 70 ? "bg-yellow-500" : "bg-emerald-500"}`}
                            style={{ width: `${Math.min(d.percent, 100)}%` }}
                          />
                        </div>
                        <span className="text-xs text-zinc-400">{d.percent}%</span>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </div>
  );
}

function StatCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="card p-4">
      <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">{label}</p>
      <p className="mt-1 text-xl font-semibold text-white">{value}</p>
    </div>
  );
}

function formatBytes(n: number): string {
  if (n < 1024 ** 3) return `${(n / 1024 / 1024).toFixed(0)} MB`;
  return `${(n / 1024 / 1024 / 1024).toFixed(1)} GB`;
}

function formatUptime(s: number): string {
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  return `${d}d ${h}h`;
}