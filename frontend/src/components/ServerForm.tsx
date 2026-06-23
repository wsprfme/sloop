"use client";

import { useState } from "react";
import { AlertCircle, X } from "lucide-react";
import { api, Server } from "@/lib/api";

interface ServerFormProps {
  server?: Server;
  onClose: () => void;
  onSaved: () => void;
}

export function ServerForm({ server, onClose, onSaved }: ServerFormProps) {
  const [label, setLabel] = useState(server?.label ?? "");
  const [host, setHost] = useState(server?.host ?? "");
  const [port, setPort] = useState(server?.port ?? 22);
  const [username, setUsername] = useState(server?.username ?? "root");
  const [authType, setAuthType] = useState<"key" | "password">(server?.authType ?? "password");
  const [credential, setCredential] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError("");
    try {
      const data = { label, host, port, username, authType, credential: credential || undefined };
      if (server) {
        await api.updateServer(server.id, data);
      } else {
        if (!credential) {
          setError("Credential wajib diisi");
          setLoading(false);
          return;
        }
        await api.createServer({ ...data, credential });
      }
      onSaved();
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-end justify-center bg-black/60 p-0 backdrop-blur-sm sm:items-center sm:p-4"
      onClick={onClose}
    >
      <form
        onSubmit={handleSubmit}
        onClick={(e) => e.stopPropagation()}
        className="card max-h-[90vh] w-full max-w-md overflow-y-auto rounded-b-none p-6 sm:rounded-xl"
      >
        <div className="mb-5 flex items-center justify-between">
          <h2 className="text-lg font-semibold text-white">{server ? "Edit VPS" : "Tambah VPS"}</h2>
          <button type="button" onClick={onClose} className="btn-ghost" aria-label="Tutup">
            <X className="h-5 w-5" />
          </button>
        </div>

        {error && (
          <p className="mb-4 flex items-center gap-2 rounded-lg border border-red-900/60 bg-red-950/40 px-3 py-2 text-sm text-red-400">
            <AlertCircle className="h-4 w-4 shrink-0" />
            {error}
          </p>
        )}

        <div className="space-y-4">
          <div>
            <label className="label">Label</label>
            <input className="input" placeholder="Contoh: Production Web" value={label} onChange={(e) => setLabel(e.target.value)} required />
          </div>
          <div className="grid grid-cols-3 gap-3">
            <div className="col-span-2">
              <label className="label">Host</label>
              <input className="input" placeholder="192.168.1.1" value={host} onChange={(e) => setHost(e.target.value)} required />
            </div>
            <div>
              <label className="label">Port</label>
              <input className="input" type="number" placeholder="22" value={port} onChange={(e) => setPort(Number(e.target.value))} />
            </div>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">Username</label>
              <input className="input" placeholder="root" value={username} onChange={(e) => setUsername(e.target.value)} required />
            </div>
            <div>
              <label className="label">Autentikasi</label>
              <select className="input" value={authType} onChange={(e) => setAuthType(e.target.value as "key" | "password")}>
                <option value="password">Password</option>
                <option value="key">SSH Key</option>
              </select>
            </div>
          </div>
          <div>
            <label className="label">{authType === "key" ? "Private Key" : "Password"}</label>
            <textarea
              className="input min-h-[100px] font-mono text-xs"
              placeholder={server ? "Kosongkan jika tidak diubah" : authType === "key" ? "-----BEGIN OPENSSH PRIVATE KEY-----" : "Password SSH"}
              value={credential}
              onChange={(e) => setCredential(e.target.value)}
            />
          </div>
        </div>

        <div className="mt-6 flex justify-end gap-2">
          <button type="button" onClick={onClose} className="btn-secondary">Batal</button>
          <button type="submit" disabled={loading} className="btn-primary">
            {loading ? "Menyimpan..." : "Simpan"}
          </button>
        </div>
      </form>
    </div>
  );
}
