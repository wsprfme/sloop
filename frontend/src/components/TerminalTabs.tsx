"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import { WebLinksAddon } from "@xterm/addon-web-links";
import { Plus, X } from "lucide-react";
import "@xterm/xterm/css/xterm.css";
import { api, wsTerminalUrl, wsTerminalsUrl } from "@/lib/api";
import { MobileKeyBar } from "./MobileKeyBar";
import { VirtualKeyboard } from "./VirtualKeyboard";
import {
  TerminalSession,
  loadSessions,
  saveSessions,
  createSession,
  addSession,
  removeSession,
} from "@/lib/sessions";
import { cn } from "@/lib/utils";

interface TerminalTabsProps {
  serverId: string;
  serverLabel: string;
}

type TabState = { sessions: TerminalSession[]; activeId: string | null };

function initialTerminalState(serverId: string): TabState {
  const loaded = loadSessions().filter((s) => s.serverId === serverId);
  return { sessions: loaded, activeId: loaded[0]?.id ?? null };
}

function isCoarsePointer(): boolean {
  return typeof window !== "undefined" && window.matchMedia("(pointer: coarse)").matches;
}

const MIN_FONT = 8;
const MAX_FONT = 22;

export function TerminalTabs({ serverId, serverLabel }: TerminalTabsProps) {
  const [{ sessions, activeId }, setTabState] = useState<TabState>(() =>
    initialTerminalState(serverId)
  );
  const setSessions = (next: TerminalSession[]) =>
    setTabState((prev) => ({ ...prev, sessions: next }));
  const setActiveId = (id: string | null) =>
    setTabState((prev) => ({ ...prev, activeId: id }));
  const containerRef = useRef<HTMLDivElement>(null);
  const terminalsRef = useRef<Map<string, { term: Terminal; fit: FitAddon; ws: WebSocket | null; reconnectTimer: ReturnType<typeof setTimeout> | null }>>(new Map());
  // Session ids we have observed in the server-side registry. Used to detect
  // sessions closed on another device so we can drop them here too.
  const serverKnownRef = useRef<Set<string>>(new Set());

  // Mobile input state.
  const [isMobile, setIsMobile] = useState(false);
  const [ctrlActive, setCtrlActive] = useState(false);
  const ctrlActiveRef = useRef(false);
  const [keyboardOpen, setKeyboardOpen] = useState(false);
  const fontSizeRef = useRef(isCoarsePointer() ? 12 : 14);

  // On touch devices the native OS keyboard is never used — we ship our own
  // on-screen keyboard. Keep xterm's textarea readonly + inputmode=none so
  // tapping the terminal can't summon the native keyboard.
  const suppressNativeKeyboard = useCallback((term: Terminal) => {
    const ta = term.textarea;
    if (!ta) return;
    ta.readOnly = true;
    ta.inputMode = "none";
    ta.autocapitalize = "off";
    ta.spellcheck = false;
    ta.setAttribute("autocorrect", "off");
    ta.setAttribute("autocomplete", "off");
  }, []);

  const setCtrl = useCallback((v: boolean) => {
    ctrlActiveRef.current = v;
    setCtrlActive(v);
  }, []);

  useEffect(() => {
    const mq = window.matchMedia("(pointer: coarse)");
    const update = () => setIsMobile(mq.matches);
    update();
    mq.addEventListener("change", update);
    return () => mq.removeEventListener("change", update);
  }, []);

  const disposeTerminal = useCallback((id: string) => {
    const entry = terminalsRef.current.get(id);
    if (entry?.reconnectTimer) clearTimeout(entry.reconnectTimer);
    entry?.ws?.close();
    entry?.term.dispose();
    terminalsRef.current.delete(id);
  }, []);

  // Apply a registry snapshot from the server: surface sessions opened on other
  // devices and drop ones closed elsewhere.
  const applyRemote = useCallback(
    (remote: { id: string; label: string }[]) => {
      const remoteById = new Map(remote.map((r) => [r.id, r.label]));

      setTabState((prev) => {
        const known = serverKnownRef.current;
        const byId = new Map<string, TerminalSession>();

        for (const s of prev.sessions) {
          const goneRemotely = known.has(s.id) && !remoteById.has(s.id);
          if (goneRemotely) {
            disposeTerminal(s.id);
            continue;
          }
          // Pick up label changes (renames) from other devices.
          const remoteLabel = remoteById.get(s.id);
          byId.set(s.id, remoteLabel ? { ...s, label: remoteLabel } : s);
        }

        for (const r of remote) {
          if (!byId.has(r.id)) {
            byId.set(r.id, { id: r.id, serverId, label: r.label });
          }
        }

        serverKnownRef.current = new Set(remoteById.keys());

        let nextSessions = Array.from(byId.values());
        let nextActive = prev.activeId;

        if (nextSessions.length === 0) {
          const s = createSession(serverId, serverLabel);
          nextSessions = [s];
          nextActive = s.id;
        } else if (!nextActive || !nextSessions.some((x) => x.id === nextActive)) {
          nextActive = nextSessions[0].id;
        }

        saveSessions(nextSessions);
        return { sessions: nextSessions, activeId: nextActive };
      });
    },
    [serverId, serverLabel, disposeTerminal]
  );

  // Reconcile by fetching the registry once (fallback / initial paint).
  const reconcile = useCallback(async () => {
    try {
      applyRemote(await api.listTerminals(serverId));
    } catch {
      // ignore; the realtime socket will catch up
    }
  }, [serverId, applyRemote]);

  // Real-time registry sync over WebSocket: tabs opened/closed on any device
  // propagate here instantly. Falls back to a one-shot fetch on mount.
  useEffect(() => {
    void reconcile();

    let ws: WebSocket | null = null;
    let closed = false;
    let retry: ReturnType<typeof setTimeout> | null = null;

    const connect = () => {
      if (closed) return;
      ws = new WebSocket(wsTerminalsUrl(serverId));
      ws.onmessage = (ev) => {
        try {
          const msg = JSON.parse(ev.data);
          if (msg.type === "sessions" && Array.isArray(msg.sessions)) {
            applyRemote(msg.sessions);
          }
        } catch {
          // ignore malformed frames
        }
      };
      ws.onclose = () => {
        if (closed) return;
        retry = setTimeout(connect, 3000);
      };
      ws.onerror = () => ws?.close();
    };
    connect();

    return () => {
      closed = true;
      if (retry) clearTimeout(retry);
      ws?.close();
    };
  }, [serverId, reconcile, applyRemote]);

  const connectTerminal = useCallback((session: TerminalSession) => {
    if (!containerRef.current) return;
    let entry = terminalsRef.current.get(session.id);

    // Already connecting or connected — never open a second socket. Two sockets
    // would each write incoming output to the same terminal, doubling every
    // byte ("a" -> "aa", "htop" -> "hhttoopp").
    if (entry?.reconnectTimer) return;
    if (entry?.ws && (entry.ws.readyState === WebSocket.CONNECTING || entry.ws.readyState === WebSocket.OPEN)) {
      return;
    }

    if (!entry) {
      const term = new Terminal({
        cursorBlink: true,
        fontSize: fontSizeRef.current,
        scrollback: 5000,
        fontFamily: "Menlo, Monaco, 'Courier New', monospace",
        theme: { background: "#0a0a0a", foreground: "#e4e4e7" },
      });
      const fit = new FitAddon();
      term.loadAddon(fit);
      term.loadAddon(new WebLinksAddon());
      entry = { term, fit, ws: null, reconnectTimer: null };
      terminalsRef.current.set(session.id, entry);

      // Register the input handler exactly once per terminal; it always targets
      // the current socket. Registering it per-connect would accumulate
      // handlers on reconnect and double-send input.
      const e = entry;
      term.onData((data) => {
        const ws = e.ws;
        if (!ws || ws.readyState !== WebSocket.OPEN) return;
        let out = data;
        if (ctrlActiveRef.current && data.length === 1) {
          const up = data.toUpperCase().charCodeAt(0);
          if (up >= 64 && up <= 95) out = String.fromCharCode(up & 0x1f);
          setCtrl(false);
        }
        ws.send(JSON.stringify({ type: "input", data: out }));
      });
    }

    const activeEntry = entry;
    const { term, fit } = activeEntry;
    const el = document.getElementById(`term-${session.id}`);
    if (el && el.childNodes.length === 0) {
      term.open(el);
      fit.fit();
      // On touch devices, suppress the native OS keyboard so tapping the
      // terminal doesn't cover the screen. Input comes from our key bar; the
      // user can summon the native keyboard explicitly via its toggle.
      if (isCoarsePointer()) {
        suppressNativeKeyboard(term);
      }
    }

    let retries = 0;
    const connect = () => {
      const ws = new WebSocket(wsTerminalUrl(session.serverId, session.id, session.label));
      activeEntry.ws = ws;

      ws.onopen = () => {
        retries = 0;
        fit.fit();
        ws.send(JSON.stringify({ type: "resize", cols: term.cols, rows: term.rows }));
      };

      ws.onmessage = (ev) => {
        try {
          const msg = JSON.parse(ev.data);
          if (msg.type === "output") term.write(msg.data);
        } catch {
          term.write(ev.data);
        }
      };

      ws.onclose = () => {
        if (retries < 3) {
          retries++;
          term.write(`\r\n\x1b[33mReconnecting (${retries}/3)...\x1b[0m\r\n`);
          activeEntry.reconnectTimer = setTimeout(() => {
            activeEntry.reconnectTimer = null;
            connect();
          }, 2000);
        } else {
          term.write("\r\n\x1b[31mConnection lost.\x1b[0m\r\n");
        }
      };
    };

    connect();
  }, [setCtrl, suppressNativeKeyboard]);

  useEffect(() => {
    if (!activeId) return;
    const session = sessions.find((s) => s.id === activeId);
    if (session) connectTerminal(session);
  }, [activeId, sessions, connectTerminal]);

  // Fit the active terminal to its container and tell the PTY the new size.
  // Robust against mobile: orientation changes, the on-screen keyboard
  // (visualViewport), sidebar drawer, and any layout reflow via ResizeObserver.
  const fitActive = useCallback(() => {
    if (!activeId) return;
    const entry = terminalsRef.current.get(activeId);
    if (!entry) return;
    try {
      entry.fit.fit();
    } catch {
      return;
    }
    if (entry.ws?.readyState === WebSocket.OPEN) {
      entry.ws.send(JSON.stringify({ type: "resize", cols: entry.term.cols, rows: entry.term.rows }));
    }
  }, [activeId]);

  // Refit whenever the active tab changes (a previously hidden terminal may
  // have a stale size).
  useEffect(() => {
    const raf = requestAnimationFrame(fitActive);
    return () => cancelAnimationFrame(raf);
  }, [fitActive]);

  // Keep native keyboard suppressed on whichever terminal becomes active.
  useEffect(() => {
    if (!activeId || !isMobile) return;
    const entry = terminalsRef.current.get(activeId);
    if (entry) suppressNativeKeyboard(entry.term);
  }, [activeId, isMobile, sessions, suppressNativeKeyboard]);

  // Send raw bytes (from the on-screen keyboard / key bar) to the active
  // terminal's PTY, applying a sticky Ctrl modifier to single characters.
  const sendToActive = useCallback(
    (data: string) => {
      if (!activeId) return;
      const entry = terminalsRef.current.get(activeId);
      if (!entry?.ws || entry.ws.readyState !== WebSocket.OPEN) return;
      let out = data;
      if (ctrlActiveRef.current && data.length === 1) {
        const up = data.toUpperCase().charCodeAt(0);
        if (up >= 64 && up <= 95) out = String.fromCharCode(up & 0x1f);
        setCtrl(false);
      }
      entry.ws.send(JSON.stringify({ type: "input", data: out }));
    },
    [activeId, setCtrl]
  );

  // Toggle our built-in on-screen keyboard (not the OS one).
  const toggleKeyboard = useCallback(() => {
    setKeyboardOpen((v) => !v);
  }, []);

  const changeFont = useCallback(
    (delta: number) => {
      const next = Math.min(MAX_FONT, Math.max(MIN_FONT, fontSizeRef.current + delta));
      if (next === fontSizeRef.current) return;
      fontSizeRef.current = next;
      terminalsRef.current.forEach(({ term }) => {
        term.options.fontSize = next;
      });
      requestAnimationFrame(fitActive);
    },
    [fitActive]
  );

  useEffect(() => {
    const onResize = () => fitActive();
    window.addEventListener("resize", onResize);
    window.addEventListener("orientationchange", onResize);
    const vv = typeof window !== "undefined" ? window.visualViewport : null;
    vv?.addEventListener("resize", onResize);

    let observer: ResizeObserver | null = null;
    if (typeof ResizeObserver !== "undefined" && containerRef.current) {
      observer = new ResizeObserver(() => fitActive());
      observer.observe(containerRef.current);
    }

    return () => {
      window.removeEventListener("resize", onResize);
      window.removeEventListener("orientationchange", onResize);
      vv?.removeEventListener("resize", onResize);
      observer?.disconnect();
    };
  }, [fitActive]);

  function handleNewTab() {
    const s = createSession(serverId, serverLabel);
    const next = addSession(sessions, s);
    setSessions(next);
    setActiveId(s.id);
  }

  async function handleRenameTab(id: string) {
    const current = sessions.find((s) => s.id === id);
    const name = prompt("Nama tab baru:", current?.label ?? "");
    if (!name || name === current?.label) return;
    const next = sessions.map((s) => (s.id === id ? { ...s, label: name } : s));
    setSessions(next);
    saveSessions(next);
    try {
      await api.renameTerminal(serverId, id, name); // syncs to other devices
    } catch {
      // best effort; the registry push will reconcile
    }
  }

  async function handleCloseTab(id: string) {
    disposeTerminal(id);
    serverKnownRef.current.delete(id);
    const next = removeSession(sessions, id);
    setSessions(next);
    if (activeId === id) {
      setActiveId(next[0]?.id ?? null);
    }
    // Terminate the SSH session on the server so it disappears everywhere.
    try {
      await api.closeTerminal(serverId, id);
    } catch {
      // best effort
    }
  }

  return (
    <div className="flex h-full flex-col">
      <div className="flex items-center gap-1 overflow-x-auto border-b border-zinc-800 bg-[var(--color-surface)] px-2">
        {sessions.map((s) => (
          <button
            key={s.id}
            onClick={() => setActiveId(s.id)}
            onDoubleClick={() => handleRenameTab(s.id)}
            title="Klik dua kali untuk ganti nama"
            className={cn(
              "group flex items-center gap-2 whitespace-nowrap rounded-t-md border-b-2 px-3 py-2 text-sm transition-colors",
              activeId === s.id
                ? "border-emerald-500 bg-[var(--color-canvas)] text-white"
                : "border-transparent text-zinc-500 hover:text-zinc-300"
            )}
          >
            {s.label}
            <span
              onClick={(e) => {
                e.stopPropagation();
                handleCloseTab(s.id);
              }}
              className="rounded p-0.5 text-zinc-600 hover:bg-zinc-700 hover:text-red-400"
            >
              <X className="h-3 w-3" />
            </span>
          </button>
        ))}
        <button onClick={handleNewTab} className="rounded p-2 text-zinc-500 hover:text-white" title="Tab baru">
          <Plus className="h-4 w-4" />
        </button>
      </div>
      <div ref={containerRef} className="relative flex-1 bg-[#0a0a0a]">
        {sessions.map((s) => (
          <div
            key={s.id}
            id={`term-${s.id}`}
            className={cn("absolute inset-0 p-2", activeId === s.id ? "visible" : "invisible")}
          />
        ))}
      </div>
      {isMobile && (
        <MobileKeyBar
          ctrlActive={ctrlActive}
          keyboardOpen={keyboardOpen}
          onToggleCtrl={() => setCtrl(!ctrlActiveRef.current)}
          onToggleKeyboard={toggleKeyboard}
          onKey={sendToActive}
          onFontDelta={changeFont}
        />
      )}
      {isMobile && keyboardOpen && (
        <VirtualKeyboard onKey={sendToActive} onClose={() => setKeyboardOpen(false)} />
      )}
    </div>
  );
}
