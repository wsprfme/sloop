"use client";

import { useEffect, useState } from "react";
import { AlertCircle, X } from "lucide-react";
import { api, Credential, Server } from "@/lib/api";
import { useAppContext } from "@/lib/app-context";

interface ServerFormProps {
  server?: Server;
  onClose: () => void;
  onSaved: () => void;
}

export function ServerForm({ server, onClose, onSaved }: ServerFormProps) {
  const { servers } = useAppContext();
  const groups = Array.from(
    new Set(servers.map((s) => s.group).filter((g): g is string => !!g))
  ).sort();

  const [label, setLabel] = useState(server?.label ?? "");
  const [group, setGroup] = useState(server?.group ?? "");
  const [host, setHost] = useState(server?.host ?? "");
  const [port, setPort] = useState(server?.port ?? 22);
  const [username, setUsername] = useState(server?.username ?? "root");
  const [authType, setAuthType] = useState<"key" | "password">(server?.authType ?? "password");
  const [credential, setCredential] = useState("");
  const [credentialId, setCredentialId] = useState("");
  const [saveAs, setSaveAs] = useState("");
  const [credentials, setCredentials] = useState<Credential[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    api.listCredentials().then(setCredentials).catch(() => {});
  }, []);

  const useSaved = credentialId !== "";

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError("");
    try {
      const data = {
        label,
        group,
        host,
        port,
        username,
        authType,
        credential: credential || undefined,
        credentialId: credentialId || undefined,
        saveAs: saveAs || undefined,
      };
      if (server) {
        await api.updateServer(server.id, data);
      } else {
        if (!useSaved && !credential) {
          setError("Credential wajib diisi (atau pilih yang tersimpan)");
          setLoading(false);
          return;
        }
        await api.createServer(data);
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
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">Label</label>
              <input className="input" placeholder="Production Web" value={label} onChange={(e) => setLabel(e.target.value)} required />
            </div>
            <div>
              <label className="label">Group</label>
              <input
                className="input"
                placeholder="Opsional, mis. prod"
                value={group}
                onChange={(e) => setGroup(e.target.value)}
                list="server-groups"
              />
              <datalist id="server-groups">
                {groups.map((g) => (
                  <option key={g} value={g} />
                ))}
              </datalist>
            </div>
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
          <div>
            <label className="label">Username</label>
            <input className="input" placeholder="root" value={username} onChange={(e) => setUsername(e.target.value)} required />
          </div>

          {credentials.length > 0 && (
            <div>
              <label className="label">Credential</label>
              <select className="input" value={credentialId} onChange={(e) => setCredentialId(e.target.value)}>
                <option value="">— Masukkan manual —</option>
                {credentials.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name} ({c.authType})
                  </option>
                ))}
              </select>
            </div>
          )}

          {!useSaved && (
            <>
              <div>
                <label className="label">Autentikasi</label>
                <select className="input" value={authType} onChange={(e) => setAuthType(e.target.value as "key" | "password")}>
                  <option value="password">Password</option>
                  <option value="key">SSH Key</option>
                </select>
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
              {credential && (
                <div>
                  <label className="label">Simpan credential ini (opsional)</label>
                  <input
                    className="input"
                    placeholder="Nama, mis. aws-key. Kosongkan jika tidak ingin disimpan"
                    value={saveAs}
                    onChange={(e) => setSaveAs(e.target.value)}
                  />
                </div>
              )}
            </>
          )}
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
