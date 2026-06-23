"use client";

import { ArrowDown, ArrowLeft, ArrowRight, ArrowUp, Keyboard, Minus, Plus } from "lucide-react";
import { cn } from "@/lib/utils";

interface MobileKeyBarProps {
  ctrlActive: boolean;
  nativeKeyboard: boolean;
  onToggleCtrl: () => void;
  onToggleNativeKeyboard: () => void;
  onKey: (data: string) => void;
  onFontDelta: (delta: number) => void;
}

// Control bytes / escape sequences for common terminal keys.
const ESC = "\x1b";
const KEYS = {
  esc: ESC,
  tab: "\t",
  up: `${ESC}[A`,
  down: `${ESC}[B`,
  right: `${ESC}[C`,
  left: `${ESC}[D`,
  ctrlC: "\x03",
  ctrlD: "\x04",
  ctrlZ: "\x1a",
  ctrlL: "\x0c",
};

export function MobileKeyBar({
  ctrlActive,
  nativeKeyboard,
  onToggleCtrl,
  onToggleNativeKeyboard,
  onKey,
  onFontDelta,
}: MobileKeyBarProps) {
  const btn =
    "flex h-9 min-w-9 shrink-0 items-center justify-center rounded-md border border-zinc-700 bg-zinc-800 px-2.5 text-xs font-medium text-zinc-200 active:bg-zinc-700";

  // Prevent the tap from stealing focus / dismissing the native keyboard.
  const tap = (fn: () => void) => (e: React.PointerEvent) => {
    e.preventDefault();
    fn();
  };

  return (
    <div
      className="flex items-center gap-1.5 overflow-x-auto border-t border-zinc-800 bg-[var(--color-surface)] px-2 py-1.5"
      style={{ paddingBottom: "calc(0.375rem + env(safe-area-inset-bottom))" }}
    >
      <button
        type="button"
        onPointerDown={tap(onToggleNativeKeyboard)}
        className={cn(btn, nativeKeyboard && "border-emerald-500 bg-emerald-600/20 text-emerald-300")}
        title="Keyboard HP"
        aria-label="Toggle keyboard HP"
      >
        <Keyboard className="h-4 w-4" />
      </button>

      <button
        type="button"
        onPointerDown={tap(onToggleCtrl)}
        className={cn(btn, ctrlActive && "border-emerald-500 bg-emerald-600/20 text-emerald-300")}
      >
        Ctrl
      </button>
      <button type="button" onPointerDown={tap(() => onKey(KEYS.esc))} className={btn}>Esc</button>
      <button type="button" onPointerDown={tap(() => onKey(KEYS.tab))} className={btn}>Tab</button>

      <span className="mx-0.5 h-5 w-px shrink-0 bg-zinc-700" />

      <button type="button" onPointerDown={tap(() => onKey(KEYS.ctrlC))} className={btn}>^C</button>
      <button type="button" onPointerDown={tap(() => onKey(KEYS.ctrlD))} className={btn}>^D</button>
      <button type="button" onPointerDown={tap(() => onKey(KEYS.ctrlZ))} className={btn}>^Z</button>
      <button type="button" onPointerDown={tap(() => onKey(KEYS.ctrlL))} className={btn}>^L</button>

      <span className="mx-0.5 h-5 w-px shrink-0 bg-zinc-700" />

      <button type="button" onPointerDown={tap(() => onKey("/"))} className={btn}>/</button>
      <button type="button" onPointerDown={tap(() => onKey("|"))} className={btn}>|</button>
      <button type="button" onPointerDown={tap(() => onKey("~"))} className={btn}>~</button>
      <button type="button" onPointerDown={tap(() => onKey("-"))} className={btn}>-</button>

      <span className="mx-0.5 h-5 w-px shrink-0 bg-zinc-700" />

      <button type="button" onPointerDown={tap(() => onKey(KEYS.up))} className={btn} aria-label="Atas">
        <ArrowUp className="h-4 w-4" />
      </button>
      <button type="button" onPointerDown={tap(() => onKey(KEYS.down))} className={btn} aria-label="Bawah">
        <ArrowDown className="h-4 w-4" />
      </button>
      <button type="button" onPointerDown={tap(() => onKey(KEYS.left))} className={btn} aria-label="Kiri">
        <ArrowLeft className="h-4 w-4" />
      </button>
      <button type="button" onPointerDown={tap(() => onKey(KEYS.right))} className={btn} aria-label="Kanan">
        <ArrowRight className="h-4 w-4" />
      </button>

      <span className="mx-0.5 h-5 w-px shrink-0 bg-zinc-700" />

      <button type="button" onPointerDown={tap(() => onFontDelta(-1))} className={btn} aria-label="Perkecil font">
        <Minus className="h-4 w-4" />
      </button>
      <button type="button" onPointerDown={tap(() => onFontDelta(1))} className={btn} aria-label="Perbesar font">
        <Plus className="h-4 w-4" />
      </button>
    </div>
  );
}
