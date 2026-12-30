import SiteBlock from "@/components/site/SiteBlock";
import { BanIcon, PlugIcon } from "lucide-react";

// A simplified connection from the consent page, with what it can do.
export default function ConnectionMockup({
  client,
  origin,
}: {
  client: string;
  origin: string;
}) {
  const settings = [
    { label: "Apps access", value: "Full access" },
    { label: "Which apps", value: "Ticket Bot, Mod Bot" },
  ];
  const blocked = [
    "Mass bans",
    "Bulk deletes",
    "Pruning members",
    "Leaving servers",
  ];

  return (
    <SiteBlock
      title={client}
      icon={PlugIcon}
      className="not-prose"
      bodyClassName="p-6"
    >
      <div className="text-sm text-muted-foreground">
        Connected from {origin} · Used 3 minutes ago
      </div>
      <div className="mt-5 grid gap-3 sm:grid-cols-2">
        {settings.map((setting) => (
          <div key={setting.label}>
            <div className="text-sm font-medium">{setting.label}</div>
            <div className="mt-1.5 rounded-lg border bg-background px-3 py-2 text-sm truncate">
              {setting.value}
            </div>
          </div>
        ))}
      </div>
      <div className="mt-6 border-t pt-5">
        <div className="flex items-center gap-2 text-sm font-medium">
          <BanIcon className="size-4 text-destructive" />
          Always blocked for clients
        </div>
        <div className="flex flex-wrap gap-2 mt-3">
          {blocked.map((item) => (
            <span
              key={item}
              className="rounded-lg bg-destructive/10 px-3 py-1 text-sm text-destructive"
            >
              {item}
            </span>
          ))}
        </div>
      </div>
    </SiteBlock>
  );
}
