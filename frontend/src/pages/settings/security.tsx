import { GoogleOAuthSettings } from "@/modules/auth/ui/GoogleOAuthSettings.tsx";
import { useAuthContext } from "@/modules/auth/hooks/useAuthContext.ts";
import { useSecuritySettings } from "@/modules/auth/hooks/useSecuritySettings.ts";
import { SecuritySettings } from "@/modules/auth/ui/security/SecuritySettings.tsx";

/** `/settings/security` */
export function SecuritySettingsPage() {
  const security = useSecuritySettings(true);
  const { auth } = useAuthContext();
  return (
    <div class="space-y-4">
      <SecuritySettings controller={security} />
      {auth.isAdmin && <GoogleOAuthSettings />}
    </div>
  );
}
