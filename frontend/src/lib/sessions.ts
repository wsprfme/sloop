export interface TerminalSession {
  id: string;
  serverId: string;
  label: string;
}

const STORAGE_KEY = "manages_terminal_sessions";

/**
 * Generate a unique id. `crypto.randomUUID` is only available in secure
 * contexts (HTTPS or localhost), so accessing the panel over plain HTTP from
 * another machine would otherwise throw "crypto.randomUUID is not a function".
 * This falls back to a manual UUIDv4 implementation when needed.
 */
export function generateId(): string {
  const c = typeof globalThis !== "undefined" ? globalThis.crypto : undefined;
  if (c && typeof c.randomUUID === "function") {
    return c.randomUUID();
  }
  // Fallback: build a v4 UUID from random bytes.
  const bytes = new Uint8Array(16);
  if (c && typeof c.getRandomValues === "function") {
    c.getRandomValues(bytes);
  } else {
    for (let i = 0; i < 16; i++) bytes[i] = Math.floor(Math.random() * 256);
  }
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, "0"));
  return `${hex.slice(0, 4).join("")}-${hex.slice(4, 6).join("")}-${hex
    .slice(6, 8)
    .join("")}-${hex.slice(8, 10).join("")}-${hex.slice(10, 16).join("")}`;
}

export function loadSessions(): TerminalSession[] {
  if (typeof window === "undefined") return [];
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    return JSON.parse(raw) as TerminalSession[];
  } catch {
    return [];
  }
}

export function saveSessions(sessions: TerminalSession[]): void {
  if (typeof window === "undefined") return;
  sessionStorage.setItem(STORAGE_KEY, JSON.stringify(sessions));
}

export function createSession(serverId: string, label: string): TerminalSession {
  return {
    id: generateId(),
    serverId,
    label,
  };
}

export function addSession(sessions: TerminalSession[], session: TerminalSession): TerminalSession[] {
  const next = [...sessions, session];
  saveSessions(next);
  return next;
}

export function removeSession(sessions: TerminalSession[], id: string): TerminalSession[] {
  const next = sessions.filter((s) => s.id !== id);
  saveSessions(next);
  return next;
}