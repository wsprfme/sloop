"use client";

import { useCallback, useEffect, useState } from "react";
import {
  AlertCircle,
  Download,
  File as FileIcon,
  Folder,
  FolderPlus,
  PencilLine,
  RefreshCw,
  Trash2,
  Upload,
} from "lucide-react";
import { api, FileEntry } from "@/lib/api";

interface FileBrowserProps {
  serverId: string;
}

function sortEntries(files: FileEntry[]): FileEntry[] {
  return [...files].sort((a, b) => {
    if (a.isDir !== b.isDir) return a.isDir ? -1 : 1;
    return a.name.localeCompare(b.name, undefined, { sensitivity: "base" });
  });
}

export function FileBrowser({ serverId }: FileBrowserProps) {
  const [path, setPath] = useState("/");
  const [files, setFiles] = useState<FileEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [actionError, setActionError] = useState("");
  const [uploading, setUploading] = useState(false);
  const [uploadProgress, setUploadProgress] = useState<{ done: number; total: number } | null>(null);
  const [dragging, setDragging] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const res = await api.listFiles(serverId, path);
      setFiles(sortEntries(res.files || []));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal memuat");
    } finally {
      setLoading(false);
    }
  }, [serverId, path]);

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      setLoading(true);
      setError("");
      try {
        const res = await api.listFiles(serverId, path);
        if (cancelled) return;
        setFiles(sortEntries(res.files || []));
      } catch (err) {
        if (cancelled) return;
        setError(err instanceof Error ? err.message : "Gagal memuat");
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [serverId, path]);

  const parts = path.split("/").filter(Boolean);

  async function handleUpload(fileList: FileList | null) {
    if (!fileList?.length) return;
    const items = Array.from(fileList);
    setUploading(true);
    setActionError("");
    setUploadProgress({ done: 0, total: items.length });
    const failed: string[] = [];
    try {
      for (let i = 0; i < items.length; i++) {
        const file = items[i];
        try {
          const form = new FormData();
          form.append("file", file);
          form.append("path", path.endsWith("/") ? path + file.name : path + "/" + file.name);
          const res = await fetch(`/api/v1/servers/${serverId}/files/upload`, {
            method: "POST",
            credentials: "include",
            body: form,
          });
          if (!res.ok) {
            const body = await res.json().catch(() => ({ error: res.statusText }));
            throw new Error(body.error || "Upload gagal");
          }
        } catch (err) {
          failed.push(`${file.name}: ${err instanceof Error ? err.message : "gagal"}`);
        } finally {
          setUploadProgress({ done: i + 1, total: items.length });
        }
      }
      if (failed.length) {
        setActionError(`Gagal upload ${failed.length}/${items.length}: ${failed.join("; ")}`);
      }
      await load();
    } finally {
      setUploading(false);
      setUploadProgress(null);
    }
  }

  async function handleDelete(filePath: string) {
    if (!confirm(`Hapus ${filePath}?`)) return;
    setActionError("");
    try {
      await api.deleteFile(serverId, filePath);
      await load();
    } catch (err) {
      setActionError(err instanceof Error ? err.message : "Gagal menghapus");
    }
  }

  async function handleMkdir() {
    const name = prompt("Nama folder:");
    if (!name) return;
    const newPath = path.endsWith("/") ? path + name : path + "/" + name;
    setActionError("");
    try {
      await api.mkdir(serverId, newPath);
      await load();
    } catch (err) {
      setActionError(err instanceof Error ? err.message : "Gagal membuat folder");
    }
  }

  function handleDownload(filePath: string) {
    window.open(`/api/v1/servers/${serverId}/files/download?path=${encodeURIComponent(filePath)}`, "_blank");
  }

  async function handleRename(filePath: string, currentName: string) {
    const newName = prompt("Nama baru:", currentName);
    if (!newName || newName === currentName) return;
    const parent = filePath.substring(0, filePath.lastIndexOf("/")) || "/";
    const newPath = parent === "/" ? `/${newName}` : `${parent}/${newName}`;
    setActionError("");
    try {
      await api.renameFile(serverId, filePath, newPath);
      await load();
    } catch (err) {
      setActionError(err instanceof Error ? err.message : "Gagal rename");
    }
  }

  return (
    <div className="flex h-full flex-col p-4 sm:p-6">
      {/* Toolbar: breadcrumb + actions */}
      <div className="mb-4 flex flex-wrap items-center gap-x-1 gap-y-2 text-sm">
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-1">
          <button onClick={() => setPath("/")} className="rounded px-1.5 py-0.5 font-medium text-emerald-400 hover:bg-zinc-800">
            root
          </button>
          {parts.map((p, i) => (
            <span key={i} className="flex items-center gap-1">
              <span className="text-zinc-600">/</span>
              <button
                onClick={() => setPath("/" + parts.slice(0, i + 1).join("/"))}
                className="rounded px-1.5 py-0.5 text-zinc-300 hover:bg-zinc-800"
              >
                {p}
              </button>
            </span>
          ))}
        </div>
        <div className="flex gap-2">
          <button
            onClick={load}
            disabled={loading}
            className="btn-secondary btn-sm"
            title="Muat ulang"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? "animate-spin" : ""}`} />
          </button>
          <button onClick={handleMkdir} disabled={uploading} className="btn-secondary btn-sm">
            <FolderPlus className="h-3.5 w-3.5" /> Folder
          </button>
          <label className={`btn-primary btn-sm ${uploading ? "pointer-events-none opacity-50" : "cursor-pointer"}`}>
            <Upload className="h-3.5 w-3.5" />
            {uploading && uploadProgress
              ? `Uploading ${uploadProgress.done}/${uploadProgress.total}`
              : "Upload"}
            <input type="file" multiple className="hidden" disabled={uploading} onChange={(e) => handleUpload(e.target.files)} />
          </label>
        </div>
      </div>

      {(error || actionError) && (
        <p className="mb-3 flex items-center gap-2 rounded-lg border border-red-900/60 bg-red-950/40 px-3 py-2 text-sm text-red-400">
          <AlertCircle className="h-4 w-4 shrink-0" />
          {error || actionError}
        </p>
      )}

      {loading ? (
        <p className="text-zinc-500">Memuat...</p>
      ) : (
        <div
          className={`table-wrap flex-1 transition-colors ${dragging ? "border-emerald-500 bg-emerald-500/5" : ""}`}
          onDragOver={(e) => {
            e.preventDefault();
            setDragging(true);
          }}
          onDragLeave={() => setDragging(false)}
          onDrop={(e) => {
            e.preventDefault();
            setDragging(false);
            handleUpload(e.dataTransfer.files);
          }}
        >
          <table className="data-table">
            <thead>
              <tr>
                <th>Nama</th>
                <th className="w-28">Ukuran</th>
                <th className="hidden w-44 sm:table-cell">Diubah</th>
                <th className="w-44 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {path !== "/" && (
                <tr>
                  <td colSpan={4}>
                    <button
                      onClick={() => setPath(path.split("/").slice(0, -1).join("/") || "/")}
                      className="flex items-center gap-2 text-emerald-400 hover:underline"
                    >
                      <Folder className="h-4 w-4" /> ..
                    </button>
                  </td>
                </tr>
              )}
              {!loading && files.length === 0 && path === "/" && (
                <tr>
                  <td colSpan={4} className="text-center text-zinc-500">
                    Folder kosong
                  </td>
                </tr>
              )}
              {files.map((f) => (
                <tr key={f.path}>
                  <td>
                    {f.isDir ? (
                      <button onClick={() => setPath(f.path)} className="flex items-center gap-2 text-left text-emerald-400 hover:underline">
                        <Folder className="h-4 w-4 shrink-0" /> {f.name}
                      </button>
                    ) : (
                      <span className="flex items-center gap-2 text-zinc-200">
                        <FileIcon className="h-4 w-4 shrink-0 text-zinc-500" /> {f.name}
                      </span>
                    )}
                  </td>
                  <td className="text-zinc-500">{f.isDir ? "—" : formatSize(f.size)}</td>
                  <td className="hidden text-zinc-500 sm:table-cell">{formatTime(f.modTime)}</td>
                  <td>
                    <div className="flex items-center justify-end gap-1">
                      {!f.isDir && (
                        <button onClick={() => handleDownload(f.path)} className="btn-ghost btn-sm text-blue-400 hover:text-blue-300" title="Download">
                          <Download className="h-3.5 w-3.5" />
                        </button>
                      )}
                      <button onClick={() => handleRename(f.path, f.name)} className="btn-ghost btn-sm text-yellow-400 hover:text-yellow-300" title="Rename">
                        <PencilLine className="h-3.5 w-3.5" />
                      </button>
                      <button onClick={() => handleDelete(f.path)} className="btn-ghost btn-sm text-red-400 hover:text-red-300" title="Hapus">
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

function formatSize(n: number): string {
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / 1024 / 1024).toFixed(1)} MB`;
}

function formatTime(iso: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (isNaN(d.getTime())) return "—";
  return d.toLocaleString();
}
