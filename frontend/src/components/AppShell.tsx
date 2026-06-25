"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { LogOut, Menu, Server as ServerIcon, X } from "lucide-react";
import { api, Server } from "@/lib/api";
import { AppContext } from "@/lib/app-context";
import { Sidebar } from "./Sidebar";
import { ServerForm } from "./ServerForm";
import { CredentialManager } from "./CredentialManager";

interface AppShellProps {
  children: React.ReactNode;
}

export function AppShell({ children }: AppShellProps) {
  const [servers, setServers] = useState<Server[]>([]);
  const [username, setUsername] = useState("");
  const [showForm, setShowForm] = useState(false);
  const [editingServer, setEditingServer] = useState<Server | undefined>();
  const [showCredentials, setShowCredentials] = useState(false);
  const [loading, setLoading] = useState(true);
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const router = useRouter();

  const refresh = useCallback(async () => {
    try {
      const [me, list] = await Promise.all([api.me(), api.listServers()]);
      setUsername(me.username);
      setServers(list);
    } catch {
      router.push("/login");
    } finally {
      setLoading(false);
    }
  }, [router]);

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      try {
        const [me, list] = await Promise.all([api.me(), api.listServers()]);
        if (cancelled) return;
        setUsername(me.username);
        setServers(list);
      } catch {
        if (!cancelled) router.push("/login");
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [router]);

  async function handleLogout() {
    await api.logout();
    router.push("/login");
  }

  function openAddForm() {
    setEditingServer(undefined);
    setShowForm(true);
    setSidebarOpen(false);
  }

  function openEditForm(server: Server) {
    setEditingServer(server);
    setShowForm(true);
  }

  async function handleDeleteServer(server: Server) {
    if (!confirm(`Hapus VPS "${server.label}" (${server.host})?`)) return;
    try {
      await api.deleteServer(server.id);
      await refresh();
      if (window.location.pathname.includes(server.id)) {
        router.push("/dashboard");
      }
    } catch (err) {
      alert(err instanceof Error ? err.message : "Gagal menghapus");
    }
  }

  async function handleDuplicateServer(server: Server) {
    try {
      await api.duplicateServer(server.id);
      await refresh();
    } catch (err) {
      alert(err instanceof Error ? err.message : "Gagal menduplikasi");
    }
  }

  if (loading) {
    return (
      <div className="flex h-dvh items-center justify-center bg-[var(--color-canvas)] text-zinc-400">
        <div className="flex items-center gap-3 text-sm">
          <span className="h-4 w-4 animate-spin rounded-full border-2 border-zinc-700 border-t-emerald-500" />
          Memuat dashboard...
        </div>
      </div>
    );
  }

  return (
    <AppContext.Provider value={{ servers, serversLoading: loading, refreshServers: refresh }}>
      <div className="flex h-dvh flex-col bg-[var(--color-canvas)] text-zinc-100">
        <header className="z-30 flex h-14 shrink-0 items-center justify-between gap-3 border-b border-zinc-800 bg-[var(--color-surface)]/80 px-3 backdrop-blur sm:px-4">
          <div className="flex items-center gap-2">
            <button
              onClick={() => setSidebarOpen(true)}
              className="btn-ghost md:hidden"
              aria-label="Buka menu"
            >
              <Menu className="h-5 w-5" />
            </button>
            <span className="flex items-center gap-2 font-semibold text-white" data-testid="dashboard-marker">
              <ServerIcon className="h-5 w-5 text-emerald-500" />
              <span className="hidden sm:inline">Manages VPS Control</span>
              <span className="sm:hidden">Manages</span>
            </span>
          </div>
          <div className="flex items-center gap-2 sm:gap-3">
            <span className="hidden items-center gap-2 text-sm text-zinc-400 sm:flex">
              <span className="flex h-7 w-7 items-center justify-center rounded-full bg-emerald-600/20 text-xs font-semibold text-emerald-400">
                {username.slice(0, 1).toUpperCase()}
              </span>
              {username}
            </span>
            <button onClick={handleLogout} className="btn-ghost text-sm" title="Logout">
              <LogOut className="h-4 w-4" />
              <span className="hidden sm:inline">Logout</span>
            </button>
          </div>
        </header>

        <div className="relative flex flex-1 overflow-hidden">
          {/* Mobile overlay */}
          {sidebarOpen && (
            <div
              className="fixed inset-0 z-30 bg-black/60 backdrop-blur-sm md:hidden"
              onClick={() => setSidebarOpen(false)}
              aria-hidden
            />
          )}

          {/* Sidebar: static on desktop, drawer on mobile */}
          <div
            className={`fixed inset-y-0 left-0 z-40 w-72 transform transition-transform duration-200 ease-out md:static md:z-auto md:w-64 md:translate-x-0 ${
              sidebarOpen ? "translate-x-0" : "-translate-x-full"
            }`}
          >
            <Sidebar
              servers={servers}
              onAddServer={openAddForm}
              onEditServer={openEditForm}
              onDeleteServer={handleDeleteServer}
              onDuplicateServer={handleDuplicateServer}
              onManageCredentials={() => setShowCredentials(true)}
              onNavigate={() => setSidebarOpen(false)}
              mobileHeader={
                <button
                  onClick={() => setSidebarOpen(false)}
                  className="btn-ghost md:hidden"
                  aria-label="Tutup menu"
                >
                  <X className="h-5 w-5" />
                </button>
              }
            />
          </div>

          <main className="flex-1 overflow-hidden">{children}</main>
        </div>

        {showForm && (
          <ServerForm
            server={editingServer}
            onClose={() => {
              setShowForm(false);
              setEditingServer(undefined);
            }}
            onSaved={refresh}
          />
        )}
        {showCredentials && <CredentialManager onClose={() => setShowCredentials(false)} />}
      </div>
    </AppContext.Provider>
  );
}
