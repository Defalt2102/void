import { getAppInviteUrl } from "@/lib/discord/invite";
import { useApp } from "@/lib/hooks/api";
import { cn } from "@/lib/utils";
import { ChevronDownIcon, ServerIcon, UserIcon } from "lucide-react";
import { siteClasses } from "../site/fonts";
import { Button } from "../ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "../ui/dropdown-menu";

export default function AppInviteButton() {
  const app = useApp();

  // Apps on the Voidlink bot have no bot of their own to invite.
  if (!app?.discord_id) return null;

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button className="w-full flex-none gap-2 sm:w-auto">
          Invite app
          <ChevronDownIcon className="size-4" />
        </Button>
      </DropdownMenuTrigger>
      {/* Rendered in <body>, outside the page's look. */}
      <DropdownMenuContent
        align="end"
        className={cn(
          siteClasses,
          "min-w-[max(12rem,var(--radix-dropdown-menu-trigger-width))] rounded-xl p-1.5"
        )}
      >
        <DropdownMenuItem asChild className="cursor-pointer gap-2 py-2">
          <a
            href={getAppInviteUrl(app.discord_id)}
            target="_blank"
            rel="noreferrer"
          >
            <ServerIcon className="size-4 text-muted-foreground" />
            Add app to server
          </a>
        </DropdownMenuItem>
        <DropdownMenuItem asChild className="cursor-pointer gap-2 py-2">
          <a
            href={getAppInviteUrl(app.discord_id, "user")}
            target="_blank"
            rel="noreferrer"
          >
            <UserIcon className="size-4 text-muted-foreground" />
            Add app to account
          </a>
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
