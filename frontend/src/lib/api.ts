const API_BASE = "/api/v1";

export interface Server {
  id: string;
  label: string;
  group?: string;
  host: string;
  port: number;
  username: string;
  authType: "key" | "password";
  hostKeyFingerprint?: string;
  status: string;
  createdAt: string;
  updatedAt: string;
}

export interface Credential {
  id: string;
  name: string;
  authType: "key" | "password";
  createdAt: string;
}

export interface Metrics {
  cpuPercent: number;
  memoryUsed: number;
  memoryTotal: number;
  memoryPercent: number;
  disk: { filesystem: string; mount: string; used: number; total: number; percent: number }[];
  network: Record<string, { rxBytes: number; txBytes: number }>;
  loadAvg: number[];
  uptimeSeconds: number;
}

export interface FileEntry {
  name: string;
  path: string;
  size: number;
  isDir: boolean;
  modTime: string;
  mode: string;
}

export interface ProcessInfo {
  pid: number;
  user: string;
  cpu: number;
  memory: number;
  command: string;
}

export interface ServiceInfo {
  name: string;
  description: string;
  state: string;
  active: string;
}

export interface FirewallStatus {
  enabled: boolean;
  rules: { number: number; action: string; from: string; to: string; details: string }[];
  raw?: string;
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    credentials: "include",
    headers: {
      "Content-Type": "application/json",
      ...options?.headers,
    },
  });
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(body.error || res.statusText);
  }
  return res.json();
}

export const api = {
  login: (username: string, password: string) =>
    request<{ status: string; username: string }>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ username, password }),
    }),
  logout: () => request<{ status: string }>("/auth/logout", { method: "POST" }),
  me: () => request<{ username: string }>("/auth/me"),
  listServers: () => request<Server[]>("/servers"),
  getServer: (id: string) => request<Server>(`/servers/${id}`),
  createServer: (data: Record<string, unknown>) =>
    request<Server>("/servers", { method: "POST", body: JSON.stringify(data) }),
  updateServer: (id: string, data: Record<string, unknown>) =>
    request<Server>(`/servers/${id}`, { method: "PUT", body: JSON.stringify(data) }),
  deleteServer: (id: string) =>
    request<{ status: string }>(`/servers/${id}`, { method: "DELETE" }),
  duplicateServer: (id: string) =>
    request<Server>(`/servers/${id}/duplicate`, { method: "POST" }),
  listCredentials: () => request<Credential[]>("/credentials"),
  createCredential: (data: { name: string; authType: string; value: string }) =>
    request<Credential>("/credentials", { method: "POST", body: JSON.stringify(data) }),
  deleteCredential: (id: string) =>
    request<{ status: string }>(`/credentials/${id}`, { method: "DELETE" }),
  testServer: (id: string) =>
    request<{ status: string }>(`/servers/${id}/test`, { method: "POST" }),
  getMetrics: (id: string) => request<Metrics>(`/servers/${id}/metrics`),
  listFiles: (id: string, path: string) =>
    request<{ path: string; files: FileEntry[] }>(`/servers/${id}/files?path=${encodeURIComponent(path)}`),
  mkdir: (id: string, path: string) =>
    request<{ status: string }>(`/servers/${id}/files/mkdir`, {
      method: "POST",
      body: JSON.stringify({ path }),
    }),
  deleteFile: (id: string, path: string) =>
    request<{ status: string }>(`/servers/${id}/files?path=${encodeURIComponent(path)}`, {
      method: "DELETE",
    }),
  renameFile: (id: string, oldPath: string, newPath: string) =>
    request<{ status: string }>(`/servers/${id}/files/rename`, {
      method: "PUT",
      body: JSON.stringify({ oldPath, newPath }),
    }),
  listProcesses: (id: string) => request<ProcessInfo[]>(`/servers/${id}/processes`),
  killProcess: (id: string, pid: number) =>
    request<{ status: string }>(`/servers/${id}/processes/${pid}`, { method: "DELETE" }),
  listServices: (id: string) => request<ServiceInfo[]>(`/servers/${id}/services`),
  serviceAction: (id: string, name: string, action: string) =>
    request<{ status: string }>(`/servers/${id}/services/${name}/${action}`, { method: "POST" }),
  getFirewall: (id: string) => request<FirewallStatus>(`/servers/${id}/firewall`),
  listTerminals: (id: string) =>
    request<{ id: string; label: string }[]>(`/servers/${id}/terminals`),
  closeTerminal: (id: string, sessionId: string) =>
    request<{ status: string }>(`/servers/${id}/terminals/${sessionId}`, { method: "DELETE" }),
  renameTerminal: (id: string, sessionId: string, label: string) =>
    request<{ status: string }>(`/servers/${id}/terminals/${sessionId}`, {
      method: "PATCH",
      body: JSON.stringify({ label }),
    }),
  addFirewallRule: (id: string, port: number, proto: string, action: string) =>
    request<{ status: string }>(`/servers/${id}/firewall/rules`, {
      method: "POST",
      body: JSON.stringify({ port, proto, action }),
    }),
  deleteFirewallRule: (id: string, num: number) =>
    request<{ status: string }>(`/servers/${id}/firewall/rules/${num}`, { method: "DELETE" }),
  auditLogs: () => request<{ id: number; action: string; detail: string; createdAt: string }[]>("/audit"),
};

export function wsTerminalUrl(serverId: string, sessionId: string, label?: string): string {
  const query = `serverId=${serverId}&sessionId=${sessionId}${
    label ? `&label=${encodeURIComponent(label)}` : ""
  }`;
  return `${wsOrigin()}/ws/terminal?${query}`;
}

export function wsTerminalsUrl(serverId: string): string {
  return `${wsOrigin()}/ws/terminals?serverId=${serverId}`;
}

function wsOrigin(): string {
  const wsBase = process.env.NEXT_PUBLIC_WS_URL;
  if (wsBase) return wsBase;
  const proto = typeof window !== "undefined" && window.location.protocol === "https:" ? "wss:" : "ws:";
  const host = typeof window !== "undefined" ? window.location.host : "localhost";
  return `${proto}//${host}`;
}