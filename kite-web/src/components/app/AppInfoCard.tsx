import { useUserQuery } from "@/lib/api/queries";
import { useApp, useAppPlan } from "@/lib/hooks/api";
import { formatDate } from "@/lib/utils";
import { CheckIcon, CopyIcon } from "lucide-react";
import { ReactNode, useEffect, useState } from "react";
import { OverviewBlock, Placeholder } from "./AppOverviewBlock";

export default function AppInfoCard() {
  const app = useApp();
  const plan = useAppPlan();
  const owner = useUserQuery(app?.owner_user_id);

  return (
    <OverviewBlock title="App details" busy={!app}>
      <dl className="grid gap-3 text-sm">
        <Detail name="App ID">
          {app && (
            <span className="flex items-center justify-end gap-1.5">
              {app.id}
              <CopyButton text={app.id} />
            </span>
          )}
        </Detail>
        <Detail name="Discord app ID">{app && (app.discord_id || "-")}</Detail>
        <Detail name="Created">
          {app && formatDate(new Date(app.created_at))}
        </Detail>
        <Detail name="Last updated">
          {app && formatDate(new Date(app.updated_at))}
        </Detail>
        <Detail name="Owner">
          {app &&
            !owner.isPending &&
            (owner.data?.success
              ? owner.data.data.display_name
              : app.owner_user_id)}
        </Detail>
        <Detail name="Plan">{plan?.title ?? "-"}</Detail>
      </dl>
    </OverviewBlock>
  );
}

// Without children, the value is still loading.
function Detail({ name, children }: { name: string; children: ReactNode }) {
  return (
    <div className="flex min-h-6 items-center justify-between gap-4">
      <dt className="flex-none text-muted-foreground">{name}</dt>
      <dd className="min-w-0 text-right tabular-nums [overflow-wrap:anywhere]">
        {children || <Placeholder className="h-3 w-24" />}
      </dd>
    </div>
  );
}

function CopyButton({ text }: { text: string }) {
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (!copied) return;
    const timer = setTimeout(() => setCopied(false), 2000);
    return () => clearTimeout(timer);
  }, [copied]);

  const Icon = copied ? CheckIcon : CopyIcon;

  return (
    <button
      type="button"
      onClick={() =>
        navigator.clipboard.writeText(text).then(
          () => setCopied(true),
          () => {}
        )
      }
      title="Copy app ID"
      className="ui-btn -my-1 grid size-7 flex-none place-items-center rounded-[9px] text-muted-foreground outline-none hover:bg-accent hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
    >
      <Icon className="size-3.5" />
      <span className="sr-only" aria-live="polite">
        {copied ? "Copied" : "Copy app ID"}
      </span>
    </button>
  );
}
