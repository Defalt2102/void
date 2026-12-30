// Shown next to every button that submits a bot token, so users agree to Voidlink
// acting as their service provider (section 12(a) of the Discord Developer
// Terms) before Voidlink uses the token.
export default function AppTokenConsent({ action }: { action: string }) {
  return (
    <p className="text-xs text-muted-foreground">
      By {action}, you agree that Voidlink runs your bot for you as your service
      provider under{" "}
      <a
        href="https://support-dev.discord.com/hc/en-us/articles/8562894815383-Discord-Developer-Terms-of-Service"
        target="_blank"
        rel="noreferrer"
        className="underline"
      >
        Discord&apos;s Developer Terms
      </a>
      .
    </p>
  );
}
