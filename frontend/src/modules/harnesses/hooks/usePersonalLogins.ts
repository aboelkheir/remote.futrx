import { useEffect, useState } from "preact/hooks";
import { harnessAuthService as service } from "@/modules/harnesses/services/harnessAuthService.ts";
import type { AgentAuthLoginSnapshot } from "@/core/models/auth.ts";
export function usePersonalLogins(
  saved: boolean,
  onSaved: (revision: number) => void,
) {
  const [items, setItems] = useState<
    Awaited<ReturnType<typeof service.personalAccounts>>
  >([]);
  const [login, setLogin] = useState<
    AgentAuthLoginSnapshot & { provider: string; needsCode: boolean }
  >();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  useEffect(() => {
    void service
      .personalAccounts()
      .then(setItems)
      .catch((e) => setError(e.message));
  }, [saved]);
  useEffect(() => {
    if (!login) return;
    let stopped = false;
    const deadline = login.expiresAt
      ? login.expiresAt * 1000
      : Date.now() + 600000;
    const timer = setInterval(async () => {
      if (Date.now() > deadline) {
        setLogin(undefined);
        setError("Login expired. Try again.");
        return;
      }
      try {
        const rows = await service.personalAccounts();
        if (
          stopped ||
          !rows.some((row) => !items.some((item) => row.id === item.id))
        )
          return;
        const catalog = await service.fetchCatalog();
        if (stopped) return;
        onSaved(
          Math.max(
            0,
            ...catalog.providers.map((p) => p.status.assignmentRevision ?? 0),
          ),
        );
        setLogin(undefined);
        setItems(rows);
        setMessage("Connected privately.");
      } catch (e) {
        if (!stopped) setError((e as Error).message);
      }
    }, 3500);
    return () => {
      stopped = true;
      clearInterval(timer);
    };
  }, [login, items, onSaved]);
  async function run(action: () => Promise<void>) {
    setBusy(true);
    setError("");
    setMessage("");
    try {
      await action();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  }
  function start(provider: string, needsCode: boolean) {
    return run(async () => {
      const result = await service.personalDevice(provider);
      if (!result.url?.startsWith("https://"))
        throw new Error("No sign-in link available. Try again later.");
      setLogin({ ...result, provider, needsCode });
    });
  }
  function submitCode(value: string) {
    if (!login) return;
    return run(async () => {
      await service.personalDevice(login.provider, value.trim());
      setLogin({ ...login, needsCode: false });
    });
  }
  function share(id: string, value: string) {
    return run(async () => {
      const shares = value
        .split(",")
        .map((x) => x.trim())
        .filter(Boolean);
      setItems(await service.personalAccounts(id, shares));
      setMessage(shares.length ? "Sharing updated." : "Private account.");
    });
  }
  return { items, login, busy, error, message, start, share, submitCode };
}
