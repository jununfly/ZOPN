"use client";

import {
  Item,
  ItemContent,
  ItemDescription,
  ItemMedia,
  ItemTitle,
} from "@zopn/ui/components/ui/item";
import { useT } from "../../i18n";

/** Mirrors `zakuAgentAvatarURL` in server/internal/handler/zaku_agent.go — an
 *  original red one-eyed mecha-head SVG as a self-contained base64 data URI (NOT
 *  the IP-encumbered Bandai/Sunrise "Zaku"). These two must move together or
 *  onboarding shows one face and the created agent another. */
export const ZAKU_AVATAR_URL =
  "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCA2NCA2NCI+PHBhdGggZD0iTTI5IDZIMzVMMzQgMTRIMzBaIiBmaWxsPSIjOTIyQjIxIi8+PHBhdGggZD0iTTE0IDE0SDUwTDU0IDM0SDEwWiIgZmlsbD0iI0MwMzkyQiIvPjxwYXRoIGQ9Ik0xNiAzNEg0OEw0MiA1NkgyMloiIGZpbGw9IiNBOTMyMjYiLz48cmVjdCB4PSIxNiIgeT0iMzAiIHdpZHRoPSIzMiIgaGVpZ2h0PSI5IiByeD0iMiIgZmlsbD0iIzFCMUIxQiIvPjxyZWN0IHg9IjI0IiB5PSIzMyIgd2lkdGg9IjE2IiBoZWlnaHQ9IjMiIHJ4PSIxLjUiIGZpbGw9IiNGNEQwM0YiLz48cmVjdCB4PSIyMCIgeT0iNDQiIHdpZHRoPSI0IiBoZWlnaHQ9IjgiIGZpbGw9IiM3QjI0MUMiLz48cmVjdCB4PSI0MCIgeT0iNDQiIHdpZHRoPSI0IiBoZWlnaHQ9IjgiIGZpbGw9IiM3QjI0MUMiLz48L3N2Zz4K";
import { StepHeading } from "./step-shell";

/**
 * The subject of step 3, stated as an object rather than a footnote.
 *
 * The step used to be titled after its dependency — "Pick an agent runtime" —
 * with Zaku named only in the grey lede. That put the thing being created in
 * the small print and the technical prerequisite in the headline, so a member
 * reached a button saying "Start with Zaku" without ever being told who that
 * is. Headline plus a card with a mark on it is what makes the introduction
 * survive not reading carefully.
 *
 * Zaku does not exist yet at this point in the flow — she is created when the
 * member commits — so this cannot render her stored avatar. It reuses the mark
 * the Runtimes page already uses for "Start with Zaku" instead, which keeps
 * the two entry points recognisably the same thing.
 */
export function ZakuIntro() {
  const { t } = useT("onboarding");
  return (
    <div className="flex flex-col gap-5">
      <StepHeading title={t(($) => $.zaku_intro.headline)} />
      <Item variant="outline">
        <ItemMedia>
          <span
            role="img"
            aria-label={t(($) => $.zaku_intro.name)}
            className="flex size-9 shrink-0 select-none items-center justify-center overflow-hidden rounded-full bg-muted"
          >
            <img src={ZAKU_AVATAR_URL} alt="" className="h-full w-full object-cover" />
          </span>
        </ItemMedia>
        <ItemContent>
          <ItemTitle>
            {t(($) => $.zaku_intro.name)}
            <span className="text-muted-foreground">
              {" · "}
              {t(($) => $.zaku_intro.role)}
            </span>
          </ItemTitle>
          <ItemDescription>{t(($) => $.zaku_intro.blurb)}</ItemDescription>
        </ItemContent>
      </Item>
    </div>
  );
}
