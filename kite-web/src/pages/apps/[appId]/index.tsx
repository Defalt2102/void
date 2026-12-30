import AppInfoCard from "@/components/app/AppInfoCard";
import AppLayout from "@/components/app/AppLayout";
import styles from "@/components/app/AppOverview.module.css";
import AppOverviewFrame from "@/components/app/AppOverviewFrame";
import AppOverviewHead from "@/components/app/AppOverviewHead";
import { getAppShellLayout } from "@/components/app/AppShell";
import AppResourceCard from "@/components/app/AppResourceCard";
import AppSetupChecklist from "@/components/app/AppSetupChecklist";
import KiteBotHome from "@/components/app/KiteBotHome";
import LogSummaryCard from "@/components/app/LogSummaryCard";
import UsageCreditsByDayChart from "@/components/app/UsageCreditsByDayChart";
import UsageCreditsByTypeChart from "@/components/app/UsageCreditsByTypeChart";
import { useApp, useAppEntities, useAppFeatures } from "@/lib/hooks/api";
import { cn } from "@/lib/utils";
import { useMemo } from "react";

export default function AppPage() {
  const app = useApp();

  // Apps on the Voidlink bot only add templates, so they have a dashboard of
  // their own. Which one is only known once the app is loaded.
  return (
    <AppOverviewFrame>
      <AppLayout>
        {!app ? null : app.bot_type === "shared" ? (
          <KiteBotHome />
        ) : (
          <CustomBotDashboard />
        )}
      </AppLayout>
    </AppOverviewFrame>
  );
}

function CustomBotDashboard() {
  const app = useApp();

  const entities = useAppEntities();
  const features = useAppFeatures();

  const entityCounts = useMemo(() => {
    // Disabled commands don't count against the limit next to them.
    return entities?.reduce((acc, entity) => {
      if (entity!.type === "command" && !entity!.enabled) return acc;
      acc[entity!.type] = (acc[entity!.type] || 0) + 1;
      return acc;
    }, {} as Record<string, number>);
  }, [entities]);

  return (
    <div className={cn(styles.page, "space-y-4 md:space-y-6")}>
      <AppOverviewHead />
      <AppSetupChecklist />
      <div className="grid grid-cols-3 gap-2 sm:gap-4 md:gap-6">
        <AppResourceCard
          title="Commands"
          count={entityCounts && (entityCounts.command || 0)}
          limit={features?.max_commands}
          actionTitle="Manage commands"
          actionHref={{
            pathname: "/apps/[appId]/commands",
            query: { appId: app?.id },
          }}
        />
        <AppResourceCard
          title="Event listeners"
          count={entityCounts && (entityCounts.event_listener || 0)}
          actionTitle="Manage events"
          actionHref={{
            pathname: "/apps/[appId]/events",
            query: { appId: app?.id },
          }}
        />
        <AppResourceCard
          title="Messages"
          count={entityCounts && (entityCounts.message || 0)}
          limit={features?.max_messages}
          actionTitle="Manage messages"
          actionHref={{
            pathname: "/apps/[appId]/messages",
            query: { appId: app?.id },
          }}
        />
      </div>
      <UsageCreditsByDayChart />
      <div className={styles.blocks}>
        <UsageCreditsByTypeChart />
        <LogSummaryCard />
        <AppInfoCard />
      </div>
    </div>
  );
}

AppPage.getLayout = getAppShellLayout;
