"use client";

import { createContext, useContext } from "react";
import { Server } from "@/lib/api";

interface AppContextValue {
  servers: Server[];
  serversLoading: boolean;
  refreshServers: () => Promise<void>;
}

export const AppContext = createContext<AppContextValue | null>(null);

export function useAppContext() {
  const ctx = useContext(AppContext);
  if (!ctx) {
    throw new Error("useAppContext must be used within AppShell");
  }
  return ctx;
}