import { cn } from "@/lib/utils";
import { ReactNode } from "react";

// Parts of a Discord message, in Discord's own colors. They go into the
// content of a DiscordReplyMockup or the reply of a demo.

export function Mention({ children }: { children: ReactNode }) {
  return (
    <span className="rounded bg-[#5865f2]/15 px-0.5 font-medium text-[#4752c4] dark:bg-[#5865f2]/30 dark:text-[#c9cdfb]">
      {children}
    </span>
  );
}

export function Embed({
  title,
  color = "#5865f2",
  fields,
  footer,
  thumbnail,
  children,
}: {
  title?: string;
  color?: string;
  fields?: { name: string; value: ReactNode }[];
  footer?: string;
  // An emoji, in place of a picture.
  thumbnail?: string;
  children?: ReactNode;
}) {
  return (
    <div
      className="mt-1.5 flex gap-3 rounded border-l-4 bg-[#f2f3f5] p-3 text-sm dark:bg-[#2b2d31]"
      style={{ borderLeftColor: color }}
    >
      <div className="min-w-0 flex-1">
        {title && (
          <div className="font-semibold text-[#060607] dark:text-[#f2f3f5]">
            {title}
          </div>
        )}
        {children && <div className="mt-1">{children}</div>}
        {fields && (
          <dl className="mt-2 grid grid-cols-2 gap-x-3 gap-y-2">
            {fields.map((field) => (
              <div key={field.name}>
                <dt className="font-semibold text-[#060607] dark:text-[#f2f3f5]">
                  {field.name}
                </dt>
                <dd>{field.value}</dd>
              </div>
            ))}
          </dl>
        )}
        {footer && (
          <div className="mt-2 text-xs text-[#5c5e66] dark:text-[#949ba4]">
            {footer}
          </div>
        )}
      </div>
      {thumbnail && (
        <div
          aria-hidden
          className="grid h-14 w-14 flex-none place-items-center rounded-lg bg-[#5865f2]/15 text-3xl"
        >
          {thumbnail}
        </div>
      )}
    </div>
  );
}

const buttonColors = {
  primary: "bg-[#5865f2] text-white hover:bg-[#4752c4]",
  success: "bg-[#248046] text-white hover:bg-[#1a6334]",
  secondary:
    "bg-[#e3e5e8] text-[#313338] hover:bg-[#d4d7dc] dark:bg-[#4e5058] dark:text-white dark:hover:bg-[#6d6f78]",
};

export function DiscordButton({
  color = "secondary",
  onClick,
  children,
}: {
  color?: keyof typeof buttonColors;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        "ui-btn rounded px-3.5 py-1.5 text-sm font-medium outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2",
        buttonColors[color]
      )}
    >
      {children}
    </button>
  );
}

// A reaction below a message, that counts the visitor's own.
export function Reaction({
  emoji,
  label,
  count,
  on,
  onClick,
}: {
  emoji: string;
  // For screen readers, what reacting means.
  label: string;
  count: number;
  on: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      aria-pressed={on}
      aria-label={`${label}, ${count}`}
      onClick={onClick}
      className={cn(
        "ui-btn flex items-center gap-1.5 rounded-lg border px-2 py-1 text-sm font-medium tabular-nums outline-none focus-visible:ring-2 focus-visible:ring-ring",
        on
          ? "border-[#5865f2] bg-[#5865f2]/15 text-[#4752c4] dark:text-[#c9cdfb]"
          : "border-transparent bg-[#f2f3f5] dark:bg-[#2b2d31]"
      )}
    >
      <span aria-hidden>{emoji}</span>
      <span key={count} className="site-pop">
        {count}
      </span>
    </button>
  );
}

// What the bot answers to a click, for the visitor only. It keeps its space
// while there's no answer, so nothing jumps.
export function EphemeralReply({ children }: { children?: ReactNode }) {
  return (
    <div aria-live="polite" className="mt-3 min-h-[62px] text-sm">
      {children && (
        <div className="site-pop rounded-lg bg-[#5865f2]/10 px-3 py-2">
          {children}
          <div className="mt-1 text-xs text-[#5c5e66] dark:text-[#949ba4]">
            Only you can see this
          </div>
        </div>
      )}
    </div>
  );
}
