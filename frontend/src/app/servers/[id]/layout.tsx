"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { AppShell } from "@/components/AppShell";
import { ServerNav } from "@/components/ServerNav";
import { api, Server } from "@/lib/api";

export default function ServerLayout({ children }: { children: React.ReactNode }) {
  const params = useParams();
  const id = params.id as string;
  const [server, setServer] = useState<Server | null>(null);

  useEffect(() => {
    api.getServer(id).then(setServer).catch(() => {});
  }, [id]);

  return (
    <AppShell>
      <div className="flex h-full flex-col">
        {server && (
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1 border-b border-zinc-800 bg-[var(--color-surface)] px-4 py-3">
            <h1 className="text-base font-semibold text-white">{server.label}</h1>
            <span className="font-mono text-xs text-zinc-500">
              {server.username}@{server.host}:{server.port}
            </span>
          </div>
        )}
        <ServerNav serverId={id} />
        <div className="flex-1 overflow-hidden">{children}</div>
      </div>
    </AppShell>
  );
}