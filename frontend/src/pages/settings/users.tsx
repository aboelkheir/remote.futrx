import { PLATFORM_SCOPE } from "@/modules/users/constants/user-roles.ts";
import { useAuthContext } from "@/modules/auth/hooks/useAuthContext.ts";
import { usePermissionAdministration } from "@/modules/permissions/hooks/usePermissionAdministration.ts";
import { useUserDirectory } from "@/modules/users/hooks/useUserDirectory.ts";
import { UsersPanel } from "@/modules/users/ui/UsersPanel.tsx";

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
    </div>
  );
}
