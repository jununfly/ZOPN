"use client";

import Link from "@/features/landing/components/landing-link";
import { Globe } from "@zopn/ui/icons";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@zopn/ui/components/ui/select";
import { cn } from "@zopn/ui/lib/utils";
import { localeLabels, locales, useLocale, type Locale } from "../i18n";
import {
  DiscordMark,
  GitHubMark,
  XMark,
  discordUrl,
  githubUrl,
  twitterUrl,
} from "../components/shared";
import { ZopnWordmark } from "@zopn/ui/components/common/zopn-wordmark";
import { Container, SiteTextLink, focusRing } from "./primitives";

const SOCIAL_LINKS = [
  { label: "GitHub", href: githubUrl, Mark: GitHubMark },
  { label: "Discord", href: discordUrl, Mark: DiscordMark },
  { label: "X", href: twitterUrl, Mark: XMark },
];

const LANGUAGE_ITEMS: { value: Locale; label: string }[] = locales.map((value) => ({ value, label: localeLabels[value] }));

export function SiteFooter() {
  const { locale, setLocale, t } = useLocale();
  const labels = t.site.footer;

  return (
    <footer className="border-t border-site-rule bg-site-canvas text-site-ink">
      <Container className="flex flex-wrap items-start justify-between gap-site-block pt-site-section pb-site-block">
        <div>
          <Link href="/" aria-label={t.site.header.home} className={cn("inline-flex items-center rounded-sm", focusRing)}>
            <ZopnWordmark aria-hidden className="h-6 text-site-ink" />
          </Link>
          <p className="mt-4 max-w-[18rem] text-site-small text-site-muted">
            {labels.tagline}
          </p>
          <ul className="mt-6 flex items-center gap-1">
            {SOCIAL_LINKS.map(({ label, href, Mark }) => (
              <li key={label}>
                <Link
                  href={href}
                  target="_blank"
                  rel="noreferrer"
                  aria-label={label}
                  className={cn(
                    "inline-flex size-8 items-center justify-center rounded-site-control text-site-muted transition-colors hover:bg-site-hover hover:text-site-ink",
                    focusRing,
                  )}
                >
                  <Mark className="size-4" />
                </Link>
              </li>
            ))}
          </ul>
        </div>

        <Select
          items={LANGUAGE_ITEMS}
          value={locale}
          onValueChange={(value) => {
            if (value) setLocale(value);
          }}
        >
          <SelectTrigger
            aria-label={labels.language}
            className={cn(
              "h-site-control-sm gap-2 rounded-site-control border-site-line pr-2 pl-2.5 text-site-small text-site-muted transition-colors hover:border-site-line-strong hover:text-site-ink data-popup-open:text-site-ink",
              focusRing,
            )}
          >
            <Globe aria-hidden className="size-4" />
            <SelectValue />
          </SelectTrigger>
          <SelectContent className="landing-light min-w-40" alignItemWithTrigger={false} side="top" align="start">
            {LANGUAGE_ITEMS.map((item) => (
              <SelectItem key={item.value} value={item.value}>
                {item.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </Container>

      <div className="border-t border-site-rule">
        <Container className="flex flex-wrap items-center justify-between gap-4 py-4 text-site-small text-site-muted">
          <p>{labels.copyright.replace("{year}", String(new Date().getFullYear()))}</p>
          <SiteTextLink href="/download" className="text-site-muted hover:text-site-ink">
            {t.site.nav.download}
          </SiteTextLink>
        </Container>
      </div>
    </footer>
  );
}
