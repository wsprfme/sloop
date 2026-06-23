import { describe, it, expect, beforeEach, vi } from "vitest";
import {
  createSession,
  addSession,
  removeSession,
  loadSessions,
  saveSessions,
} from "./sessions";

describe("terminal sessions", () => {
  beforeEach(() => {
    const store: Record<string, string> = {};
    global.window = {
      sessionStorage: {
        getItem: (k: string) => store[k] ?? null,
        setItem: (k: string, v: string) => {
          store[k] = v;
        },
        removeItem: (k: string) => {
          delete store[k];
        },
        clear: () => {},
        key: () => null,
        length: 0,
      },
    } as unknown as Window & typeof globalThis;
    vi.stubGlobal("crypto", { randomUUID: () => "test-uuid" });
  });

  it("creates and persists sessions", () => {
    const s = createSession("srv-1", "VPS-1");
    expect(s.id).toBe("test-uuid");
    const list = addSession([], s);
    expect(list).toHaveLength(1);
    expect(loadSessions()).toHaveLength(1);
  });

  it("removes sessions", () => {
    const s = createSession("srv-1", "VPS-1");
    saveSessions([s]);
    const next = removeSession([s], s.id);
    expect(next).toHaveLength(0);
    expect(loadSessions()).toHaveLength(0);
  });
});