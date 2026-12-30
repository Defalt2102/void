import HomeFooter from "@/components/home/HomeFooter";
import HomeLayout from "@/components/home/HomeLayout";
import PrototypeLogin from "@/components/prototype/PrototypeLogin";
import { PageHero, siteWidth } from "@/components/site/Section";
import { Button } from "@/components/ui/button";
import { usePrototypeLogoutMutation } from "@/lib/api/mutations";
import { usePrototypeQuery } from "@/lib/api/queries";
import { cn } from "@/lib/utils";
import dynamic from "next/dynamic";

const PrototypeUsageChart = dynamic(
  () => import("@/components/prototype/PrototypeUsageChart"),
  { ssr: false }
);

// Not linked anywhere. This file is part of the public website, so anything
// secret has to come from the API, which checks the login.
export default function PrototypePage() {
  const { data: res, isError } = usePrototypeQuery();
  const logout = usePrototypeLogoutMutation();

  return (
    <HomeLayout title="Prototype" noindex>
      <PageHero
        title="Prototype"
        actions={
          res?.success && (
            <Button
              variant="outline"
              disabled={logout.isPending}
              onClick={() => logout.mutate()}
            >
              Log out
            </Button>
          )
        }
      />
      <main className={cn(siteWidth, "pb-24")}>
        {res?.success ? (
          <PrototypeUsageChart usage={res.data} />
        ) : res?.error.code === "login_required" ? (
          <PrototypeLogin />
        ) : (
          <p className="text-muted-foreground" role="status">
            {res
              ? res.error.message
              : isError
              ? "This page can't be loaded right now."
              : "Loading…"}
          </p>
        )}
      </main>
      <HomeFooter />
    </HomeLayout>
  );
}
