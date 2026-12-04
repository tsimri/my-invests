import i18n, { TFunction } from "i18next";
import { initReactI18next } from "react-i18next";
import { Language, SetLanguage } from "../bindings/my-invests/internal/settings/service";
import en from "./locales/en.json";
import pl from "./locales/pl.json";

export const supportedLanguages = ["pl", "en"] as const;
export type SupportedLanguage = (typeof supportedLanguages)[number];

function isSupported(lang: string): lang is SupportedLanguage {
  return (supportedLanguages as readonly string[]).includes(lang);
}

function systemLanguage(): SupportedLanguage {
  const lang = navigator.language.slice(0, 2);
  return isSupported(lang) ? lang : "en";
}

export async function initI18n(): Promise<void> {
  const saved = await Language();
  await i18n.use(initReactI18next).init({
    resources: { en: { translation: en }, pl: { translation: pl } },
    lng: isSupported(saved) ? saved : systemLanguage(),
    fallbackLng: "en",
    interpolation: { escapeValue: false },
  });
  document.documentElement.lang = i18n.language;
}

export async function changeLanguage(lang: SupportedLanguage): Promise<void> {
  await SetLanguage(lang);
  await i18n.changeLanguage(lang);
  document.documentElement.lang = lang;
}

// Go services return stable error codes as messages, optionally followed by
// ": detail" (e.g. a line number); see the Err* variables in internal/.
export function translateError(t: TFunction, error: unknown): string {
  const message = error instanceof Error ? error.message : String(error);
  const [code, ...rest] = message.split(": ");
  const key = `errors.${code}`;
  return i18n.exists(key) ? t(key, { detail: rest.join(": ") }) : t("errors.unexpected", { message });
}
