import { VoiceTranscriptionSettings } from "@/modules/users/ui/VoiceTranscriptionSettings.tsx";
import { NvidiaPool } from "@/modules/users/ui/NvidiaPool.tsx";
import { PLATFORM_SCOPE } from "@/modules/users/constants/user-roles.ts";
import { useAuthContext } from "@/modules/auth/hooks/useAuthContext.ts";
import { usePermissionAdministration } from "@/modules/permissions/hooks/usePermissionAdministration.ts";
import { useUserDirectory } from "@/modules/users/hooks/useUserDirectory.ts";
import { UsersPanel } from "@/modules/users/ui/UsersPanel.tsx";
import { GoogleOAuthSettings } from "@/modules/auth/ui/GoogleOAuthSettings.tsx";

/** `/settings/users` */
export function UsersSettingsPage() {
  const { auth } = useAuthContext();
  const userDirectory = useUserDirectory(auth.isAdmin);
  const permissions = usePermissionAdministration(auth.isAdmin);

  return (
    <div class="space-y-4">
      <UsersPanel
        currentEmail={auth.email}
        isAdmin={auth.isAdmin}
        users={userDirectory.users}
        loading={userDirectory.loading}
        error={userDirectory.error}
        googleEnabled={auth.googleOAuthEnabled}
        onAdd={userDirectory.add}
        onRemove={userDirectory.remove}
        onDisabled={userDirectory.setDisabled}
        onSetRole={userDirectory.setRole}
        customRoles={permissions.roles}
        bindings={permissions.bindings}
        onBindRole={(userEmail, roleId) =>
          permissions.addBinding({ roleId, userEmail, scope: PLATFORM_SCOPE })
        }
        onUnbindRole={(userEmail, roleId) =>
          permissions.removeBinding({
            roleId,
            userEmail,
            scope: PLATFORM_SCOPE,
          })
        }
      />
      {auth.isAdmin && <NvidiaPool />}
      {auth.isAdmin && (
        <details class="rounded-card border border-line bg-surface">
          <summary class="cursor-pointer px-4 py-3 text-sm font-medium">
            Google sign-in and voice settings
          </summary>
          <div class="space-y-4 p-3 pt-0">
            <GoogleOAuthSettings />
            <VoiceTranscriptionSettings />
          </div>
        </details>
      )}
    </div>
  );
}
