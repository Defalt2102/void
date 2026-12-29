import AdminPage from "@/components/app/AdminPage";
import AdminReasonDialog from "@/components/app/AdminReasonDialog";
import BotAvatar from "@/components/app/BotAvatar";
import LoadingButton from "@/components/common/LoadingButton";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import {
  useAdminAppApproveMutation,
  useAdminAppBlockMutation,
  useAdminAppRemoveMutation,
  useUserBanCreateMutation,
} from "@/lib/api/mutations";
import { useAdminAppEntitiesQuery } from "@/lib/api/queries";
import { useAdminApps, useUser } from "@/lib/hooks/api";
import { AdminApp, App } from "@/lib/types/wire.gen";
import Link from "next/link";
import { useState } from "react";
import { toast } from "sonner";

const filters = {
  all: { label: "All", match: () => true },
  pending: {
    label: "Waiting for approval",
    match: (app: App) => app.review_status === "pending",
  },
  running: { label: "Running", match: (app: App) => app.enabled },
  stopped: {
    label: "Stopped",
    match: (app: App) => !app.enabled && app.review_status === "approved",
  },
  blocked: {
    label: "Disabled by an admin",
    match: (app: App) => app.review_status === "blocked",
  },
};

// AdminAppsPage is where admins see everyone's apps, approve new ones, and
// disable or delete the ones that break the rules.
export default function AdminAppsPage() {
  return (
    <AdminPage
      title="Apps"
      description="Everyone's apps, the ones waiting for approval first, then the newest."
      className="container max-w-4xl py-12"
    >
      <AppList />
    </AdminPage>
  );
}

function AppList() {
  const apps = useAdminApps();
  const [filter, setFilter] = useState<keyof typeof filters>("all");
  const [search, setSearch] = useState("");

  if (!apps) return null;

  const query = search.trim().toLowerCase();
  const found = apps
    .flatMap((a) => (a ? [a] : []))
    .filter(({ app, owner }) =>
      [
        app.name,
        app.id,
        app.discord_id,
        owner?.display_name,
        owner?.discord_username,
        owner?.discord_id,
      ].some((v) => v?.toLowerCase().includes(query))
    );
  const shown = found.filter(({ app }) => filters[filter].match(app));

  return (
    <div className="space-y-4">
      <Input
        value={search}
        aria-label="Search apps"
        placeholder="Search by name, owner or ID"
        onChange={(e) => setSearch(e.target.value)}
      />
      <div className="flex flex-wrap gap-2">
        {Object.entries(filters).map(([key, { label, match }]) => (
          <Button
            key={key}
            size="sm"
            variant={filter === key ? "default" : "outline"}
            aria-pressed={filter === key}
            onClick={() => setFilter(key as keyof typeof filters)}
          >
            {label} ({found.filter(({ app }) => match(app)).length})
          </Button>
        ))}
      </div>
      {shown.map((a) => (
        <AppEntry key={a.app.id} entry={a} />
      ))}
      {!shown.length && (
        <p className="text-sm text-muted-foreground">No apps found.</p>
      )}
    </div>
  );
}

function StatusBadge({ app }: { app: App }) {
  if (app.review_status === "pending")
    return <Badge>Waiting for approval</Badge>;
  if (app.review_status === "blocked")
    return <Badge variant="destructive">Disabled by an admin</Badge>;
  if (!app.enabled) return <Badge variant="secondary">Stopped</Badge>;
  return <Badge variant="outline">Running</Badge>;
}

function AppEntry({ entry: { app, owner } }: { entry: AdminApp }) {
  const user = useUser();
  const [showContent, setShowContent] = useState(false);
  const approveMutation = useAdminAppApproveMutation();
  const blockMutation = useAdminAppBlockMutation();
  const removeMutation = useAdminAppRemoveMutation();
  const banMutation = useUserBanCreateMutation();

  // finish tells the admin how it went, and returns whether it worked.
  function finish(
    res: { success: true } | { success: false; error: { message: string } },
    done: string
  ) {
    if (res.success) {
      toast.success(done);
    } else {
      toast.error(res.error.message);
    }
    return res.success;
  }

  return (
    <Card className="p-5 space-y-3">
      <div className="flex items-start gap-4">
        <BotAvatar
          app={app}
          className="size-12 flex-none rounded-xl"
          fallbackClassName="rounded-xl bg-muted text-muted-foreground"
        />
        <div className="min-w-0 space-y-1">
          <div className="flex flex-wrap items-center gap-2">
            <span className="font-semibold break-words">{app.name}</span>
            <StatusBadge app={app} />
          </div>
          <div className="text-sm text-muted-foreground break-words">
            By {owner?.display_name} (@{owner?.discord_username})
          </div>
          <div className="text-xs text-muted-foreground">
            {app.discord_guild_count ?? "Unknown number of"} servers · Created{" "}
            {new Date(app.created_at).toLocaleDateString()}
            {app.discord_id && ` · Bot ID ${app.discord_id}`}
          </div>
        </div>
      </div>
      {app.description && (
        <p className="text-sm whitespace-pre-wrap break-words">
          {app.description}
        </p>
      )}
      {app.review_status !== "pending" && app.disabled_reason && (
        <blockquote className="border-l-2 pl-3 text-sm whitespace-pre-wrap break-words">
          {app.disabled_reason}
        </blockquote>
      )}
      {showContent && <AppContent appId={app.id} />}
      <div className="flex flex-wrap gap-2">
        {app.review_status !== "approved" && (
          <LoadingButton
            size="sm"
            loading={approveMutation.isPending}
            onClick={async () =>
              finish(
                await approveMutation.mutateAsync(app.id),
                `Approved ${app.name}`
              )
            }
          >
            Approve
          </LoadingButton>
        )}
        <Button
          size="sm"
          variant="outline"
          onClick={() => setShowContent(!showContent)}
        >
          {showContent ? "Hide content" : "Show content"}
        </Button>
        {owner && (
          <Button size="sm" variant="outline" asChild>
            <Link
              href={{
                pathname: "/admin/popups",
                query: { user: owner.discord_id },
              }}
            >
              Message owner
            </Link>
          </Button>
        )}
        {app.review_status !== "blocked" && (
          <AdminReasonDialog
            title={
              app.review_status === "pending"
                ? `Reject ${app.name}?`
                : `Disable ${app.name}?`
            }
            description="The app can't run until an admin approves it. The owner sees the reason."
            confirm={app.review_status === "pending" ? "Reject" : "Disable"}
            onConfirm={async (reason) =>
              finish(
                await blockMutation.mutateAsync({ appId: app.id, reason }),
                `Disabled ${app.name}`
              )
            }
          >
            <Button size="sm" variant="outline">
              {app.review_status === "pending" ? "Reject" : "Disable"}
            </Button>
          </AdminReasonDialog>
        )}
        <AdminReasonDialog
          title={`Delete ${app.name}?`}
          description="This deletes the app with its commands, event listeners, messages, variables and logs for good. It can't be undone. The bot itself stays on Discord, but Voidlink no longer runs it."
          confirm="Delete for good"
          onConfirm={async (reason) =>
            finish(
              await removeMutation.mutateAsync({ appId: app.id, reason }),
              `Deleted ${app.name}`
            )
          }
        >
          <Button size="sm" variant="destructive">
            Delete
          </Button>
        </AdminReasonDialog>
        {user && owner && owner.id !== user.id && (
          <AdminReasonDialog
            title={`Ban ${owner.display_name} from Voidlink?`}
            description="This logs them out everywhere and stops every app they own. You can lift it under Bans."
            confirm="Ban owner"
            onConfirm={async (reason) =>
              finish(
                await banMutation.mutateAsync({
                  user_id: owner.id,
                  feature: "kite",
                  reason,
                }),
                `Banned ${owner.display_name}`
              )
            }
          >
            <Button size="sm" variant="ghost">
              Ban owner
            </Button>
          </AdminReasonDialog>
        )}
      </div>
    </Card>
  );
}

// AppContent lists the names of the commands and the like in the app, so
// admins can tell what it does.
function AppContent({ appId }: { appId: string }) {
  const { data } = useAdminAppEntitiesQuery(appId, true);
  if (!data) return <p className="text-sm text-muted-foreground">Loading...</p>;
  if (!data.success) {
    return (
      <p className="text-sm text-muted-foreground">
        Failed to load: {data.error.message}
      </p>
    );
  }
  if (!data.data.length) {
    return (
      <p className="text-sm text-muted-foreground">
        There&apos;s nothing in this app yet.
      </p>
    );
  }
  return (
    <ul className="space-y-1 text-sm">
      {data.data.map(
        (e) =>
          e && (
            <li key={`${e.type}/${e.id}`} className="break-words">
              <span className="text-muted-foreground">
                {e.type.replaceAll("_", " ")}
              </span>{" "}
              {e.name}
              {!e.enabled && " (off)"}
            </li>
          )
      )}
    </ul>
  );
}
