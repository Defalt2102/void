import LegalPage from "@/components/home/LegalPage";
import env from "@/lib/env/client";
import { formatLegalDate, legalUpdatedAt } from "@/lib/legal";
import Link from "next/link";

const discordTerms = [
  { title: "Terms of Service", href: "https://discord.com/terms" },
  { title: "Community Guidelines", href: "https://discord.com/guidelines" },
  {
    title: "Developer Terms of Service",
    href: "https://support-dev.discord.com/hc/en-us/articles/8562894815383-Discord-Developer-Terms-of-Service",
  },
  {
    title: "Developer Policy",
    href: "https://support-dev.discord.com/hc/en-us/articles/8563934450327-Discord-Developer-Policy",
  },
];

function EmailLink() {
  return (
    <a href={`mailto:${env.NEXT_PUBLIC_CONTACT_EMAIL}`}>
      {env.NEXT_PUBLIC_CONTACT_EMAIL}
    </a>
  );
}

export default function TermsOfServicePage() {
  return (
    <LegalPage
      noindex
      title="Terms of Service"
      updated={formatLegalDate(legalUpdatedAt)}
    >
      <p>
        These terms are an agreement between you and NuggetStudio Inc.
        (&quot;Voidlink&quot;, &quot;we&quot;, &quot;us&quot;). They cover
        nuggetguild.com, the dashboard, the API and the bots Voidlink runs for
        you. Voidlink is free: there are no paid plans, and we never ask you for
        payment details.
      </p>

      <h2 id="account">1. Your account</h2>
      <p>
        You must be at least 18 years old to use Voidlink. You log in with your
        Discord account and are responsible for what happens through it and for
        the apps you create. Collaborators you invite can change your app, so
        only invite people you trust. Everyone with the Manage Server permission
        in the server of a Quick setup app can change and delete it.
      </p>

      <h2 id="acceptable-use">2. What you may build</h2>
      <p>
        You&apos;re responsible for what your bot does and for the content you
        add, and you must follow the law and Discord&apos;s rules:
      </p>
      <ul>
        {discordTerms.map(({ title, href }) => (
          <li key={href}>
            <a href={href} target="_blank" rel="noreferrer">
              {title}
            </a>
          </li>
        ))}
      </ul>
      <p>
        Don&apos;t use Voidlink to harm, harass or deceive people, to send spam,
        to share illegal content, to collect data people don&apos;t expect you
        to collect, or to attack or overload Voidlink, Discord or other
        services. Voidlink isn&apos;t affiliated with or endorsed by Discord.
      </p>

      <h2 id="service-provider">3. Voidlink as your service provider</h2>
      <p>
        This section applies to apps with Custom setup, which run on a Discord
        application you own. You stay its developer towards Discord. By adding
        its bot token to Voidlink, you instruct us to run it for you, and we
        agree to:
      </p>
      <ul>
        <li>
          only use the Discord APIs, your bot token and the data we get through
          them for you, at your direction, to run your application in compliance
          with the Discord Developer Terms of Service, and for no other purpose;
        </li>
        <li>
          keep your bot token encrypted and never show it to you or your
          collaborators again;
        </li>
        <li>
          follow the Discord Developer Terms of Service and Developer Policy as
          if we were in your place;
        </li>
        <li>
          stop using the Discord APIs for your app immediately when you delete
          it, and promptly delete the data we have for it.
        </li>
      </ul>
      <p>
        Your instructions are the flows, messages and settings of your app, and
        what you and your collaborators do for it in the dashboard or through
        our API. You also instruct us to send you notices about your app through
        your bot, which you can turn off in its settings, and to tell people who
        use the bot when it&apos;s paused because it ran out of credits. This is
        our written agreement under section 12(a) of the Discord Developer Terms
        of Service.
      </p>

      <h2 id="data-processing">4. Data processing agreement</h2>
      <p>
        When an app with Custom setup runs, Voidlink processes personal data of
        people on Discord for you. You are the controller of this data and
        Voidlink is your processor. This section is our agreement under Art. 28
        GDPR. For the Voidlink bot, which runs apps with Quick setup, we are the
        controller, see the <Link href="/privacy#kite-bot">Privacy Policy</Link>
        .
      </p>
      <ul>
        <li>
          Subject, purpose and duration: receiving, storing, using and sending
          data to run your bot as you build it, for as long as the app exists.
        </li>
        <li>
          Data and people: user IDs, names, avatars, roles, messages and other
          data about Discord users and server members that Discord sends to your
          bot or that your flows request, store or send elsewhere.
        </li>
        <li>
          Instructions: we only process this data on your instructions, as
          described in section 3, unless the law requires otherwise. If we think
          an instruction breaks data protection law, we&apos;ll tell you.
        </li>
        <li>
          Confidentiality: everyone who can access the data is bound to it.
        </li>
        <li>
          Security: we protect the data with appropriate technical and
          organizational measures under Art. 32 GDPR. Among them, bot tokens and
          secrets are stored encrypted, and only the people who run Voidlink
          have access.
        </li>
        <li>
          Subprocessors: you allow us to use the providers listed in the{" "}
          <Link href="/privacy#recipients">Privacy Policy</Link>, also outside
          the EU with the safeguards described there. We bind them to the same
          obligations. We list new ones there before we use them, and you can
          object by contacting us.
        </li>
        <li>
          Help: we help you answer requests from the people the data is about
          and meet your obligations under Art. 32 to 36 GDPR, as far as we can.
        </li>
        <li>
          Breaches: we tell you without undue delay if we become aware of a
          breach that affects this data.
        </li>
        <li>
          Deletion: when you delete your app, we delete its data as described in
          the Privacy Policy, unless the law requires us to keep it. You can ask
          us for a copy before.
        </li>
        <li>
          Checks: we give you the information you need to check that we follow
          this section, and allow and contribute to audits, normally by
          answering your questions in writing.
        </li>
      </ul>

      <h2 id="content">5. Your content and templates</h2>
      <p>
        You keep all rights to what you add to Voidlink, and give us the rights
        we need to store, run and show it to provide Voidlink to you and your
        collaborators. When you share a template or share code, other users may
        add it to their apps for free, change it there, and keep it if you
        delete it later. Only share what you have the rights to, and never put
        secrets or other people&apos;s personal data in it.
      </p>
      <p id="moderation">
        Templates must follow section 2 and the{" "}
        <a
          href={`${env.NEXT_PUBLIC_DOCS_LINK}/guides/publishing-templates#template-rules`}
        >
          template rules
        </a>
        . They are their creators&apos; responsibility, so check what a template
        can do before you add it. You can report a template on its page, and any
        illegal content by email to <EmailLink />. A person looks at every
        report. If you disagree with our decision, tell us by email or on
        Discord.
      </p>

      <h2 id="availability">6. A free service</h2>
      <p>
        We work to keep Voidlink running, but it&apos;s free and we can&apos;t
        promise that it&apos;s always available, that it has no errors, or that
        a feature stays. We may change limits and features at any time.
        We&apos;ll try to tell you in advance about changes that affect you
        significantly. Keep your own copy of anything you can&apos;t afford to
        lose.
      </p>

      <h2 id="liability">7. Liability</h2>
      <p>
        We are liable without limitation for intent and gross negligence, for
        injury to life, body or health, under mandatory product liability law,
        and where we have given a guarantee.
      </p>
      <p>
        For slight negligence, we are only liable if we breach an obligation
        that is essential for this agreement and that you may regularly rely on,
        and only for the damage that was typical and foreseeable. Otherwise, we
        aren&apos;t liable for slight negligence. If data is lost, we are then
        only liable for the effort of restoring it from copies you could
        reasonably have kept. These limits also apply to the people who work for
        us.
      </p>

      <h2 id="termination">8. Ending the agreement</h2>
      <p>
        You can stop using Voidlink and delete your apps at any time. To delete
        your account, email us. We can end the agreement with two weeks&apos;
        notice. If you break these terms, we can disable a flow or bot, remove
        content or suspend your account. We&apos;ll usually warn you first,
        unless it&apos;s serious or we have to act right away.
      </p>

      <h2 id="other">9. Changes and applicable law</h2>
      <p>
        We may change these terms for a valid reason, like new features or
        changes in the law. We&apos;ll tell you at least two weeks before
        changes that put you at a disadvantage apply, and you can stop using
        Voidlink if you don&apos;t agree.
      </p>
      <p>
        German law applies, excluding the UN Convention on Contracts for the
        International Sale of Goods. If you are a consumer, this doesn&apos;t
        take away the protection of the mandatory laws of the country you live
        in. If a part of these terms is invalid, the rest stays valid.
      </p>

      <h2 id="contact">10. Contact</h2>
      <p>
        Questions about these terms? Email us at <EmailLink />.
      </p>
    </LegalPage>
  );
}
