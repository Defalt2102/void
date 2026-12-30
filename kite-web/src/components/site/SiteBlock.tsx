import { cn } from "@/lib/utils";
import { LucideIcon } from "lucide-react";
import { ReactNode } from "react";

// A window like the blocks on a VoidSync canvas: a header with an icon and a
// name, and the content below. Frame every showcase and mockup with it.
export default function SiteBlock({
  title,
  icon: Icon,
  actions,
  className,
  bodyClassName,
  children,
}: {
  title: ReactNode;
  icon: LucideIcon;
  // Small buttons or a badge at the right of the header.
  actions?: ReactNode;
  className?: string;
  bodyClassName?: string;
  children: ReactNode;
}) {
  return (
    <div className={cn("site-card flex flex-col", className)}>
      <div className="flex h-11 flex-none items-center gap-2.5 border-b pl-4 pr-2">
        <Icon className="h-4 w-4 flex-none text-primary" />
        <div className="min-w-0 flex-1 truncate text-sm font-semibold">
          {title}
        </div>
        {actions}
      </div>
      <div className={cn("min-h-0 flex-1 p-4", bodyClassName)}>{children}</div>
    </div>
  );
}
