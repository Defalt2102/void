import SiteBlock from "@/components/site/SiteBlock";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { BotIcon } from "lucide-react";

// A static copy of the Create app dialog of the dashboard.
export default function CreateAppMockup() {
  return (
    <SiteBlock
      title="Create app"
      icon={BotIcon}
      className="not-prose"
      bodyClassName="space-y-4 p-6"
    >
      <div className="text-sm text-muted-foreground">
        Voidlink runs your bot for you. You only need to create it in Discord
        first, which takes about a minute.
      </div>
      <div className="space-y-2">
        <Label>Bot token</Label>
        <Input type="password" value="placeholder-token-value" readOnly />
      </div>
      <div className="flex justify-end">
        <Button tabIndex={-1}>Create app</Button>
      </div>
    </SiteBlock>
  );
}
