import { useAppStateStatusQuery } from "@/lib/api/queries";
import { useApp } from "@/lib/hooks/api";
import { cn, formatNumber } from "@/lib/utils";
import AppInviteButton from "./AppInviteButton";
import { Placeholder } from "./AppOverviewBlock";
import BotAvatar from "./BotAvatar";

export default function AppOverviewHead() {
  const app = useApp();

  const installs = [
    installCount(app?.discord_guild_count, "server"),
    installCount(app?.discord_user_install_count, "user install"),
  ].filter(Boolean);

  return (
    <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
      <div className="flex min-w-0 flex-1 items-center gap-4">
        <BotAvatar className="size-14 flex-none" />
        <div className="min-w-0">
          <h1 className="site-title text-2xl [overflow-wrap:anywhere] sm:text-3xl">
            {app ? app.name : <Placeholder className="h-6 w-48" />}
          </h1>
          <div className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1.5 text-sm text-muted-foreground">
            <StatusChip appId={app?.id} />
            {installs.length > 0 && (
              <span title="Approximate counts from Discord, updated daily">
                {installs.join(", ")}
              </span>
            )}
          </div>
        </div>
      </div>
      <AppInviteButton />
    </div>
  );
}

function StatusChip({ appId }: { appId?: string }) {
  const { data, isPending } = useAppStateStatusQuery(appId);

  if (isPending) return <Placeholder className="h-6 w-20" />;

  const online = data?.success ? data.data.online : undefined;

  return (
    <span className="inline-flex h-6 items-center gap-1.5 rounded-full border bg-card px-2.5 text-xs font-medium text-foreground">
      <span
        className={cn(
          "size-2 rounded-full",
          online
            ? "bg-green-600 dark:bg-green-500"
            : "border-2 border-muted-foreground"
        )}
      />
      {online === undefined ? "Status unknown" : online ? "Online" : "Offline"}
    </span>
  );
}

// Discord's counts are missing until they've been fetched once.
function installCount(count: number | null | undefined, name: string) {
  if (count == null) return null;
  return `${formatNumber(count)} ${name}${count === 1 ? "" : "s"}`;
}
