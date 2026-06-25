"use client";

import { useEffect, useState } from "react";
import { AlertCircle, KeyRound, Trash2, X } from "lucide-react";
import { api, Credential } from "@/lib/api";

export function CredentialManager({ onClose }: { onClose: () => void }) {
  const [creds, setCreds] = useState<Credential[]>([]);
  const [name, setName] = useState("");
  const [authType, setAuthType] = useState<"key" | "password">("key");
  const [value, setValue] = useState("");
  const [adding, setAdding] = useState(false);
  const [error, setError] = useState("");

  function load() {
    api.listCredentials().then(setCreds).catch(() => {});
  }
  useEffect(load, []);

  async function handleAdd(e: React.FormEvent) {
    e.preventDefault();
    if (!name || !value) return;
    setAdding(true);
    setError("");
    try {
      await api.createCredential({ name, authType, value });
      setName("");
      setValue("");
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan");
    } finally {
      setAdding(false);
    }
  }

  async function handleDelete(c: Credential) {
    if (!confirm(`Hapus credential "${c.name}"? Server yang sudah memakainya tidak terpengaruh.`)) return;
    try {
      await api.deleteCredential(c.id);
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menghapus");
    }
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-end justify-center bg-black/60 p-0 backdrop-blur-sm sm:items-center sm:p-4"
      onClick={onClose}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className="card max-h-[90vh] w-full max-w-md overflow-y-auto rounded-b-none p-6 sm:rounded-xl"
      >
        <div className="mb-5 flex items-center justify-between">
          <h2 className="flex items-center gap-2 text-lg font-semibold text-white">
            <KeyRound className="h-5 w-5 text-emerald-500" /> Credentials
          </h2>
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

        {creds.length === 0 ? (
          <p className="mb-4 text-sm text-zinc-500">Belum ada credential tersimpan.</p>
        ) : (
          <ul className="mb-5 divide-y divide-zinc-800 rounded-lg border border-zinc-800">
            {creds.map((c) => (
              <li key={c.id} className="flex items-center justify-between gap-3 px-3 py-2 text-sm">
                <span className="min-w-0 truncate">
                  <span className="font-medium text-zinc-200">{c.name}</span>
                  <span className="ml-2 text-xs text-zinc-500">{c.authType}</span>
                </span>
                <button
                  onClick={() => handleDelete(c)}
                  className="btn-ghost btn-sm text-red-400 hover:text-red-300"
                  aria-label="Hapus"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              </li>
            ))}
          </ul>
        )}

        <form onSubmit={handleAdd} className="space-y-3 border-t border-zinc-800 pt-4">
          <p className="text-sm font-medium text-zinc-300">Tambah credential</p>
          <div className="grid grid-cols-2 gap-3">
            <input className="input" placeholder="Nama (aws-key)" value={name} onChange={(e) => setName(e.target.value)} required />
            <select className="input" value={authType} onChange={(e) => setAuthType(e.target.value as "key" | "password")}>
              <option value="key">SSH Key</option>
              <option value="password">Password</option>
            </select>
          </div>
          <textarea
            className="input min-h-[90px] font-mono text-xs"
            placeholder={authType === "key" ? "-----BEGIN OPENSSH PRIVATE KEY-----" : "Password"}
            value={value}
            onChange={(e) => setValue(e.target.value)}
            required
          />
          <div className="flex justify-end">
            <button type="submit" disabled={adding} className="btn-primary">
              {adding ? "Menyimpan..." : "Simpan credential"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
