import { NvidiaPool } from "@/modules/users/ui/NvidiaPool.tsx";
import { PersonalKey } from "@/modules/harnesses/ui/PersonalKey.tsx";
import { useAuthContext } from "@/modules/auth/hooks/useAuthContext.ts";
import { useSecuritySettings } from "@/modules/auth/hooks/useSecuritySettings.ts";
import { SecuritySettings } from "@/modules/auth/ui/security/SecuritySettings.tsx";

/** `/settings/security` */
export function SecuritySettingsPage() {
  const security = useSecuritySettings(true);
  const { agentAuth } = useAuthContext();
  return (
    <div class="space-y-4">
      <SecuritySettings controller={security} />
      <NvidiaPool personal />
      <PersonalKey onSaved={agentAuth.assignmentsSaved} />
    </div>
  );
}
