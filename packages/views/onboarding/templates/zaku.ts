import type { ZakuOnboardingLanguage } from "@zopn/core/onboarding";

export type ZakuContentLang = ZakuOnboardingLanguage;

interface LocalizedText {
  en: string;
  zh: string;
  ko: string;
  ja: string;
}

export interface ZakuOnboardingDefinition {
  title: string;
  language: ZakuContentLang;
}

/**
 * Zaku's name, description, avatar, permissions, and system instructions are
 * NOT here — they are server constants delivered by `POST /api/agents/zaku`.
 * Keeping them out of the client is what lets Zopn update Zaku's prompt by
 * deploying, and stops a client from minting an agent that claims Zaku's
 * identity.
 *
 * The chat title stays client-side: it names a session this member is opening,
 * in the language they are currently using.
 */
const ZAKU_CHAT_TITLE: LocalizedText = {
  en: "Getting started with Zaku",
  zh: "和 Zaku 开始",
  ko: "Zaku와 시작하기",
  ja: "Zaku と始める",
};

export function getZakuOnboarding(
  lang: ZakuContentLang,
): ZakuOnboardingDefinition {
  return {
    title: ZAKU_CHAT_TITLE[lang],
    language: lang,
  };
}
