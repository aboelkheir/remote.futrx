import { useState } from "preact/hooks";
import { useAuthContext } from "@/modules/auth/hooks/useAuthContext.ts";
import { HarnessAuthSettingsList } from "@/modules/harnesses/ui/HarnessAuthSettings.tsx";
import {
  HarnessTabList,
  harnessTabIds,
  type HarnessTab,
} from "@/modules/harnesses/ui/HarnessTabList.tsx";
import { NvidiaPool } from "@/modules/users/ui/NvidiaPool.tsx";
import { PersonalKey } from "@/modules/harnesses/ui/PersonalKey.tsx";
import { VoiceTranscriptionSettings } from "@/modules/users/ui/VoiceTranscriptionSettings.tsx";

type Section = "personal" | "team" | "managed" | "voice";
/** /settings/harnesses */
export function HarnessesSettingsPage() {
  const { auth, agentAuth } = useAuthContext();
  const [active, setActive] = useState<Section>("personal");
  const tabs: HarnessTab<Section>[] = [
    { id: "personal", label: "My connections" },
  ];
  if (auth.isAdmin)
    tabs.push(
      { id: "team", label: "Team providers" },
      { id: "managed", label: "Managed harnesses" },
      { id: "voice", label: "Voice transcription" },
    );
  const selected = auth.isAdmin ? active : "personal";
  return (
    <div class="space-y-4">
      <HarnessTabList
        label="Connection settings"
        tabs={tabs}
        selected={selected}
        onSelect={setActive}
      />
      {tabs.map(({ id }) => {
        const ids = harnessTabIds(id);
        return (
          <div
            key={id}
            id={ids.panel}
            aria-labelledby={ids.tab}
            role="tabpanel"
            hidden={selected !== id}
            class="space-y-4"
          >
            {id === "personal" ? (
              <>
                <NvidiaPool personal />
                <PersonalKey onSaved={agentAuth.assignmentsSaved} />
              </>
            ) : id === "team" ? (
              <NvidiaPool />
            ) : id === "voice" ? (
              <VoiceTranscriptionSettings />
            ) : (
              <HarnessAuthSettingsList />
            )}
          </div>
        );
      })}
    </div>
  );
}
