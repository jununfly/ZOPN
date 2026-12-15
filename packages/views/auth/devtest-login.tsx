"use client";

import { useCallback, useState } from "react";
import { Button } from "@zopn/ui/components/ui/button";
import { Input } from "@zopn/ui/components/ui/input";
import { Label } from "@zopn/ui/components/ui/label";
import { Checkbox } from "@zopn/ui/components/ui/checkbox";
import { useAuthStore } from "@zopn/core/auth";
import { useT } from "../i18n";

// Device identity for the dev-test allowlist (design plan §3, decision Q7=A).
// Web and Desktop both authenticate in a browser context, so the device key is a
// UUID this browser mints once and keeps in localStorage. It is a WEAK,
// convenience identifier — clearing site data or a private window resets it —
// which is acceptable because the allowlist is a test-box convenience, not a
// security boundary. The CLI instead reports its machine daemon_id.
const DEVICE_KEY_STORAGE = "zopn_device_key";

export function getOrCreateDeviceKey(): string {
  let value: string | null = null;
  try {
    value = localStorage.getItem(DEVICE_KEY_STORAGE);
  } catch {
    // localStorage can throw in a sandboxed/limited context; fall back to a
    // per-session value rather than blocking login.
    return "ephemeral-device";
  }
  if (value) return value;
  const fresh = mintUuid();
  try {
    localStorage.setItem(DEVICE_KEY_STORAGE, fresh);
  } catch {
    // Non-fatal: a fresh key is returned even if we cannot persist it.
  }
  return fresh;
}

function mintUuid(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  // Fallback for environments without crypto.randomUUID.
  return "xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx".replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0;
    const v = c === "x" ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
}

interface DevTestLoginFormProps {
  /** Invoked after a successful test-account session lands, so the caller can
   *  seed workspaces and navigate exactly like the normal sign-in flow. */
  onAuthenticated: () => void | Promise<void>;
}

/**
 * Dev-only sign-in panel for the built-in test accounts (test0..9 / password
 * "test"). Rendered by LoginPage ONLY when `NODE_ENV === "development"`, so it is
 * dead-code-eliminated from production web and desktop bundles. The paired server
 * route (`POST /auth/dev-test-login`) likewise does not exist in a release build.
 */
export function DevTestLoginForm({ onAuthenticated }: DevTestLoginFormProps) {
  const { t } = useT("auth");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [clearTestData, setClearTestData] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      if (!username) return;
      setLoading(true);
      setError("");
      try {
        await useAuthStore
          .getState()
          .loginWithTestAccount(
            username.trim().toLowerCase(),
            password,
            getOrCreateDeviceKey(),
            clearTestData,
          );
        await onAuthenticated();
      } catch (err) {
        setError(
          err instanceof Error ? err.message : t(($) => $.dev_test.failed),
        );
        setLoading(false);
      }
    },
    [username, password, clearTestData, onAuthenticated, t],
  );

  return (
    <div
      data-testid="devtest-login"
      className="w-full border-t pt-4 text-left"
    >
      <p className="mb-3 text-body text-muted-foreground">
        {t(($) => $.dev_test.section)}
      </p>
      <form onSubmit={handleSubmit} className="space-y-3">
        <div className="space-y-1.5">
          <Label htmlFor="devtest-username">{t(($) => $.dev_test.username)}</Label>
          <Input
            id="devtest-username"
            autoComplete="off"
            placeholder={t(($) => $.dev_test.username_placeholder)}
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            disabled={loading}
          />
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="devtest-password">{t(($) => $.dev_test.password)}</Label>
          <Input
            id="devtest-password"
            type="password"
            autoComplete="off"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            disabled={loading}
          />
        </div>
        <label className="flex items-center gap-2 text-body">
          <Checkbox
            checked={clearTestData}
            onCheckedChange={(checked) => setClearTestData(checked === true)}
            disabled={loading}
          />
          <span>{t(($) => $.dev_test.clear_data)}</span>
        </label>
        {error && <p className="text-body text-destructive">{error}</p>}
        <Button type="submit" variant="outline" className="w-full" disabled={loading}>
          {loading
            ? t(($) => $.dev_test.signing_in)
            : t(($) => $.dev_test.sign_in)}
        </Button>
      </form>
    </div>
  );
}
