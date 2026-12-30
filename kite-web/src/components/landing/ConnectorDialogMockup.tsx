import SiteBlock from "@/components/site/SiteBlock";
import { PlugIcon } from "lucide-react";

// A simplified dialog of an AI client for adding Voidlink as an MCP server, like
// Claude's "Add custom connector".
export default function ConnectorDialogMockup({
  title,
  button,
}: {
  title: string;
  button: string;
}) {
  const fields = [
    { label: "Name", value: "Voidlink" },
    {
      label: "Remote MCP server URL",
      value: "https://nuggetguild.com/api/mcp",
    },
  ];

  return (
    <SiteBlock
      title={title}
      icon={PlugIcon}
      className="not-prose"
      bodyClassName="p-6"
    >
      <div className="space-y-4">
        {fields.map((field) => (
          <div key={field.label}>
            <div className="text-sm font-medium">{field.label}</div>
            <div className="mt-1.5 rounded-lg border bg-background px-3 py-2 text-sm font-mono truncate">
              {field.value}
            </div>
          </div>
        ))}
      </div>
      <div className="mt-6 flex justify-end gap-2">
        <div className="rounded-xl border px-4 py-2 text-sm font-medium">
          Cancel
        </div>
        <div className="rounded-xl bg-primary px-4 py-2 text-sm font-medium text-primary-foreground">
          {button}
        </div>
      </div>
    </SiteBlock>
  );
}
