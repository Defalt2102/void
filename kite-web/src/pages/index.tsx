import HomeAISection from "@/components/home/HomeAISection";
import HomeCTASection from "@/components/home/HomeCTASection";
import HomeFAQSection, { FAQList } from "@/components/home/HomeFAQSections";
import HomeFeaturesSection from "@/components/home/HomeFeaturesSection";
import HomeFooter from "@/components/home/HomeFooter";
import HomeHeroSection from "@/components/home/HomeHeroSection";
import HomeHowItWorksSection from "@/components/home/HomeHowItWorksSection";
import HomeLayout from "@/components/home/HomeLayout";
import HomeProfileSection from "@/components/home/HomeProfileSection";
import HomeStatsSection from "@/components/home/HomeStatsSection";
import HomeUseCasesSection from "@/components/home/HomeUseCasesSection";
import HomeVoidSyncSection from "@/components/home/HomeVoidSyncSection";
import { faqJsonLd, softwareApplicationJsonLd } from "@/lib/seo";
import { fetchStats, Stats, withApiData } from "@/lib/apiData";
import { GetStaticProps } from "next";

type Props = { stats: Stats };

export const getStaticProps: GetStaticProps<Props> = async () => {
  return withApiData({ stats: await fetchStats() });
};

export default function Home({ stats }: Props) {
  return (
    <HomeLayout jsonLd={[softwareApplicationJsonLd, faqJsonLd(FAQList)]}>
      <HomeHeroSection />
      <HomeStatsSection initial={stats} />
      <HomeUseCasesSection />
      <HomeFeaturesSection />
      <HomeHowItWorksSection />
      <HomeAISection />
      <HomeProfileSection />
      <HomeVoidSyncSection />
      <HomeFAQSection />
      <HomeCTASection />
      <HomeFooter />
    </HomeLayout>
  );
}
