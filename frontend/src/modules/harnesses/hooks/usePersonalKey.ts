import { useState } from "preact/hooks";
import { harnessAuthService } from "@/modules/harnesses/services/harnessAuthService.ts";
export function usePersonalKey() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [saved, setSaved] = useState(false);
  async function save(provider: string, key: string) {
    setBusy(true);
    setError("");
    setSaved(false);
    try {
      const result = await harnessAuthService.personal(provider, key.trim());
      setSaved(true);
      return result;
    } catch (err) {
      setError((err as Error).message);
      return false;
    } finally {
      setBusy(false);
    }
  }
  return { busy, error, saved, save };
}
