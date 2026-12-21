import { useEffect, useState } from "preact/hooks";
import { userService } from "@/modules/users/services/userService.ts";
type VoiceSettings = { configured: boolean };

export function useVoiceSettings() {
  const [settings, setSettings] = useState<VoiceSettings | null>(null);
  const [apiKey, setApiKey] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let cancelled = false;
    userService
      .voice("GET")
      .then((value) => {
        if (!cancelled) setSettings(value);
      })
      .catch((cause) => {
        if (!cancelled) setError((cause as Error).message);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  async function save(event: Event) {
    event.preventDefault();
    if (!apiKey.trim()) return;
    setSaving(true);
    setError("");
    try {
      setSettings(await userService.voice("PUT", { apiKey: apiKey.trim() }));
      setApiKey("");
    } catch (cause) {
      setError((cause as Error).message);
    } finally {
      setSaving(false);
    }
  }

  async function remove() {
    setSaving(true);
    setError("");
    try {
      setSettings(await userService.voice("DELETE"));
      setApiKey("");
    } catch (cause) {
      setError((cause as Error).message);
    } finally {
      setSaving(false);
    }
  }

  return { settings, apiKey, setApiKey, loading, saving, error, save, remove };
}
