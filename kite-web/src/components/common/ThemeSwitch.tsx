import { useTheme } from "next-themes";
import { useEffect, useState } from "react";
import { cn } from "@/lib/utils";
import { MoonStarIcon, SunIcon } from "lucide-react";
import { flushSync } from "react-dom";
import { Button } from "../ui/button";

// On the public site, the new theme washes over the page from the button, see
// site.css.
function washFrom(button: HTMLElement, change: () => void) {
  if (
    !document.startViewTransition ||
    !document.body.classList.contains("void-site") ||
    window.matchMedia("(prefers-reduced-motion: reduce)").matches
  ) {
    change();
    return;
  }
  const root = document.documentElement;
  const rect = button.getBoundingClientRect();
  root.style.setProperty("--tx", `${rect.left + rect.width / 2}px`);
  root.style.setProperty("--ty", `${rect.top + rect.height / 2}px`);
  root.dataset.wash = "";
  document
    .startViewTransition(() => flushSync(change))
    .finished.finally(() => delete root.dataset.wash);
}

export default function ThemeSwitch({ className }: { className?: string }) {
  // resolvedTheme is the theme that is shown, also when the setting is
  // "system". It's only known on the client, so show the moon until mounted.
  const { resolvedTheme, setTheme } = useTheme();
  const [mounted, setMounted] = useState(false);
  useEffect(() => setMounted(true), []);
  const theme = mounted ? resolvedTheme : "dark";

  return (
    <Button
      variant="ghost"
      size="icon"
      className={cn("-m-2", className)}
      aria-label="Toggle theme"
      onClick={(e) =>
        washFrom(e.currentTarget, () =>
          setTheme(theme === "dark" ? "light" : "dark")
        )
      }
    >
      {theme === "dark" ? (
        <MoonStarIcon className="h-6 w-6" />
      ) : (
        <SunIcon className="h-6 w-6" />
      )}
    </Button>
  );
}
