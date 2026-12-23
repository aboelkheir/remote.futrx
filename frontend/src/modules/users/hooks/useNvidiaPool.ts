import { useState, useEffect, useCallback } from "preact/hooks";
import { userService } from "@/modules/users/services/userService.ts";
import type { NvidiaEdit, NvidiaKey } from "@/modules/users/models/user.ts";

export function useNvidiaPool(personal: boolean) {
  const [message, setMessage] = useState("");
  const [rows, setRows] = useState<NvidiaKey[]>([]);
  const [busy, setBusy] = useState(true);
  const [error, setError] = useState("");
  const edit = useCallback(
    async (input: NvidiaEdit) => {
      setBusy(true);
      setError("");
      try {
        setMessage("");
        const result = await userService.nvidia(input, personal);
        if (input.action === "test")
          setMessage("Connected · " + result[0].count + " models reported");
        else {
          setRows(result);
          if (input.action !== "list")
            setMessage(
              "Saved. Open the model picker in chat to see available models.",
            );
        }
        return true;
      } catch (e) {
        setError((e as Error).message);
        return false;
      } finally {
        setBusy(false);
      }
    },
    [personal],
  );
  useEffect(() => {
    void edit({ action: "list" });
  }, [edit]);
  return { rows, message, busy, error, edit };
}
