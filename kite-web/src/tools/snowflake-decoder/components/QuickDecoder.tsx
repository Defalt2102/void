import SiteBlock from "@/components/site/SiteBlock";
import { ArrowLink } from "@/components/site/Section";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { SnowflakeIcon } from "lucide-react";
import { useState } from "react";
import { decodeSnowflake } from "../snowflake";

// In UTC, so the server and the browser render the same.
const format = new Intl.DateTimeFormat("en-US", {
  dateStyle: "long",
  timeZone: "UTC",
});

// A small snowflake decoder that works right on the overview of the tools.
export default function QuickDecoder() {
  const [value, setValue] = useState("1083038298513887292");
  const decoded = decodeSnowflake(value);

  return (
    <SiteBlock title="Try it: how old is this ID?" icon={SnowflakeIcon}>
      <Label htmlFor="quick-id">ID of a user, server, or message</Label>
      <Input
        id="quick-id"
        inputMode="numeric"
        value={value}
        onChange={(e) => setValue(e.target.value.trim())}
        className="mt-2 font-mono"
      />
      <div
        aria-live="polite"
        className="mt-4 rounded-xl border bg-background p-4"
      >
        <div className="text-sm text-muted-foreground">
          {decoded ? "Created on" : "Not a Discord ID"}
        </div>
        <div
          key={decoded?.timestamp}
          className="site-title site-pop mt-1 text-2xl"
        >
          {decoded ? format.format(decoded.timestamp) : "17 to 20 digits"}
        </div>
      </div>
      <ArrowLink
        href={
          decoded
            ? `/tools/snowflake-decoder?id=${value}`
            : "/tools/snowflake-decoder"
        }
        className="mt-4 text-sm"
      >
        See everything in it
      </ArrowLink>
    </SiteBlock>
  );
}
