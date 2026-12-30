import { cn } from "@/lib/utils";
import { CSSProperties, useRef } from "react";
import { useOnScreen } from "./motion";

// The black hole of VoidSync, drawn with CSS. The disk reaches about 0.8 times
// the size past each side, so leave room or clip it.
export default function BlackHole({
  size,
  className,
}: {
  // In px, or any CSS length.
  size: number | string;
  className?: string;
}) {
  const ref = useRef<HTMLSpanElement>(null);
  const onScreen = useOnScreen(ref);

  return (
    <span
      ref={ref}
      aria-hidden
      className={cn("black-hole", className)}
      style={
        {
          "--d": typeof size === "number" ? `${size}px` : size,
        } as CSSProperties
      }
      data-rest={onScreen ? undefined : ""}
    >
      <i className="glow" />
      <i className="disk" />
      <i className="halo" />
      <i className="core" />
      <i className="disk front" />
    </span>
  );
}
