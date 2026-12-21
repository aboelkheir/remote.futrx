import { useState, useEffect, useCallback } from "preact/hooks";
import { userService } from "@/modules/users/services/userService.ts";
import type { NvidiaEdit, NvidiaKey } from "@/modules/users/models/user.ts";

export function useNvidiaPool() {
  const [rows, setRows] = useState<NvidiaKey[]>([]);
  const [busy, setBusy] = useState(true);
  const [error, setError] = useState("");
  const edit = useCallback(async (input: NvidiaEdit) => {
    setBusy(true);
    setError("");
    try {
      setRows(await userService.nvidia(input));
      return true;
    } catch (e) {
      setError((e as Error).message);
      return false;
    } finally {
      setBusy(false);
    }
  }, []);
  useEffect(() => {
    void edit({ action: "list" });
  }, [edit]);
  return { rows, busy, error, edit };
}
