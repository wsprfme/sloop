"use client";

import { useState } from "react";
import { ArrowBigUp, ChevronDown, CornerDownLeft, Delete } from "lucide-react";
import { cn } from "@/lib/utils";

interface VirtualKeyboardProps {
  // Send a raw string to the terminal. Letters honor the Ctrl modifier in the
  // parent's send function.
  onKey: (data: string) => void;
  onClose: () => void;
}

type Mode = "abc" | "sym" | "sym2";

// Special key tokens.
const SHIFT = "\u0001shift";
const BKSP = "\u0001bksp";
const ENTER = "\u0001enter";
const SPACE = "\u0001space";
const TO_SYM = "\u0001123";
const TO_SYM2 = "\u0001#+=";
const TO_ABC = "\u0001abc";

const LAYOUTS: Record<Mode, string[][]> = {
  abc: [
    ["q", "w", "e", "r", "t", "y", "u", "i", "o", "p"],
    ["a", "s", "d", "f", "g", "h", "j", "k", "l"],
    [SHIFT, "z", "x", "c", "v", "b", "n", "m", BKSP],
    [TO_SYM, ",", SPACE, ".", ENTER],
  ],
  sym: [
    ["1", "2", "3", "4", "5", "6", "7", "8", "9", "0"],
    ["@", "#", "$", "&", "-", "_", "=", "+", "(", ")"],
    [TO_SYM2, "*", "/", "\\", ":", ";", "!", "?", BKSP],
    [TO_ABC, "'", '"', SPACE, "`", ENTER],
  ],
  sym2: [
    ["[", "]", "{", "}", "<", ">", "|", "~", "^", "%"],
    [TO_SYM, "`", "=", "+", "\\", "/", "*", "&", BKSP],
    [TO_ABC, "_", "-", SPACE, ".", ENTER],
  ],
};

export function VirtualKeyboard({ onKey, onClose }: VirtualKeyboardProps) {
  const [mode, setMode] = useState<Mode>("abc");
  const [shift, setShift] = useState(false);

  function press(token: string) {
    switch (token) {
      case SHIFT:
        setShift((s) => !s);
        return;
      case BKSP:
        onKey("\x7f");
        return;
      case ENTER:
        onKey("\r");
        return;
      case SPACE:
        onKey(" ");
        return;
      case TO_SYM:
        setMode("sym");
        return;
      case TO_SYM2:
        setMode("sym2");
        return;
      case TO_ABC:
        setMode("abc");
        return;
      default: {
        const ch = mode === "abc" && shift ? token.toUpperCase() : token;
        onKey(ch);
        if (shift) setShift(false); // one-shot shift
      }
    }
  }

  const rows = LAYOUTS[mode];

  return (
    <div
      className="select-none border-t border-zinc-800 bg-[var(--color-surface)] px-1 pt-1"
      style={{ paddingBottom: "calc(0.25rem + env(safe-area-inset-bottom))" }}
    >
      <div className="mb-1 flex items-center justify-between px-1">
        <span className="text-[11px] font-medium uppercase tracking-wider text-zinc-500">
          Keyboard
        </span>
        <button
          type="button"
          onPointerDown={(e) => {
            e.preventDefault();
            onClose();
          }}
          className="flex h-7 items-center gap-1 rounded-md px-2 text-xs text-zinc-400 active:bg-zinc-800"
          aria-label="Tutup keyboard"
        >
          <ChevronDown className="h-4 w-4" /> Tutup
        </button>
      </div>

      {rows.map((row, i) => (
        <div key={i} className="mb-1 flex w-full gap-1">
          {row.map((token) => (
            <KeyButton
              key={token}
              token={token}
              shift={shift}
              onPress={press}
            />
          ))}
        </div>
      ))}
    </div>
  );
}

function KeyButton({
  token,
  shift,
  onPress,
}: {
  token: string;
  shift: boolean;
  onPress: (token: string) => void;
}) {
  const base =
    "flex h-11 items-center justify-center rounded-md bg-zinc-700/70 text-sm font-medium text-zinc-100 active:bg-zinc-600";

  let content: React.ReactNode = token;
  let extra = "flex-1";
  let active = false;

  switch (token) {
    case SHIFT:
      content = <ArrowBigUp className="h-5 w-5" />;
      extra = "flex-[1.5]";
      active = shift;
      break;
    case BKSP:
      content = <Delete className="h-5 w-5" />;
      extra = "flex-[1.5]";
      break;
    case ENTER:
      content = <CornerDownLeft className="h-5 w-5" />;
      extra = "flex-[1.8]";
      break;
    case SPACE:
      content = "";
      extra = "flex-[4]";
      break;
    case TO_SYM:
      content = "123";
      extra = "flex-[1.6]";
      break;
    case TO_SYM2:
      content = "#+=";
      extra = "flex-[1.6]";
      break;
    case TO_ABC:
      content = "ABC";
      extra = "flex-[1.6]";
      break;
    default:
      content = shift && /^[a-z]$/.test(token) ? token.toUpperCase() : token;
  }

  return (
    <button
      type="button"
      onPointerDown={(e) => {
        e.preventDefault();
        onPress(token);
      }}
      className={cn(base, extra, active && "bg-emerald-600 text-white")}
    >
      {content}
    </button>
  );
}
