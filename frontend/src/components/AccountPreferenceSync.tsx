import React from "react";
import { useAccount } from "@/contexts/AccountContext";
import i18n from "@/i18n/config";
import { normalizeAccountPreferenceLanguage } from "@/utils/adminAuth";
import { readStoredLanguage, writeLanguageCookie } from "@/utils/language";

const AccountPreferenceSync = () => {
  const { account, updatePreferences } = useAccount();
  const syncedAccount = React.useRef<string | null>(null);

  React.useLayoutEffect(() => {
    if (!account?.logged_in || !account.uuid) {
      syncedAccount.current = null;
      return;
    }
    if (syncedAccount.current === account.uuid) return;
    syncedAccount.current = account.uuid;

    const savedLanguage = normalizeAccountPreferenceLanguage(account.language);
    if (savedLanguage) {
      void i18n.changeLanguage(savedLanguage);
      writeLanguageCookie(savedLanguage);
      return;
    }
    const localLanguage =
      normalizeAccountPreferenceLanguage(readStoredLanguage()) ||
      normalizeAccountPreferenceLanguage(i18n.resolvedLanguage) ||
      normalizeAccountPreferenceLanguage(i18n.language) ||
      "en-US";
    void updatePreferences({ language: localLanguage }).catch((error) => {
      console.warn("Failed to initialize account preferences:", error);
    });
  }, [account, updatePreferences]);

  return null;
};

export default AccountPreferenceSync;
