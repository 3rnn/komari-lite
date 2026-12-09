import i18next from "i18next";
import { initReactI18next } from "react-i18next";
import LanguageDetector from "i18next-browser-languagedetector";
import en from "./locales/en.json";
import {
  LANGUAGE_STORAGE_KEY,
  readStoredLanguage,
  writeLanguageCookie,
} from "@/utils/language";

const resources = {
  en: {
    translation: en,
  },
  "en-US": {
    translation: en,
    name: "English",
  },
  "en-GB": {
    translation: en,
  },
  "en-CA": {
    translation: en,
  },
  "en-AU": {
    translation: en,
  },
};

writeLanguageCookie(readStoredLanguage());

i18next.on("languageChanged", (language) => {
  writeLanguageCookie(language);
});

const i18n = i18next;

void i18n
  .use(LanguageDetector)
  .use(initReactI18next)
  .init({
    resources,
    fallbackLng: "en-US",
    lng: "en-US",
    supportedLngs: Object.keys(resources),
    interpolation: {
      escapeValue: false, // React handles XSS
    },
    detection: {
      // Do not detect browser language; use the explicit selection or the existing default.
      order: ["localStorage"],
      caches: ["localStorage"],
      lookupLocalStorage: LANGUAGE_STORAGE_KEY,
    },
  });

export default i18n;
export { resources };
