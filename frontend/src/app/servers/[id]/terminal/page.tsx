"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { TerminalTabs } from "@/components/TerminalTabs";
import { api, Server } from "@/lib/api";

export default function TerminalPage() {
  const params = useParams();
  const id = params.id as string;
  const [server, setServer] = useState<Server | null>(null);

  useEffect(() => {
    api.getServer(id).then(setServer);
  }, [id]);

  if (!server) return <p className="p-4 text-zinc-500">Memuat...</p>;

  return (
    <div className="h-full">
      <TerminalTabs key={id} serverId={id} serverLabel={server.label} />
    </div>
  );
}