# Odoo Remote

This branch starts from Remote 0.53.0. It installs Remote on a fresh Ubuntu
24.04 server. It does not install an Odoo database or migrate an existing host.

## Install a reviewed revision

Point the base hostname, its wildcard and the wildcard under dev at the new
host. Keep SSH key access working and expose TCP 80 and 443. Run the following
from the reviewed checkout on the new server only.

```sh
sudo bash infra/install-odoo.sh "$HOSTNAME_FOR_REMOTE" "$(git rev-parse HEAD)"
```

The wrapper refuses an existing installation and checks the requested commit
against the fork. It uses the selected-checkout handoff in the upstream
installer. Keep operator sites in /etc/caddy/*.caddy. Use reviewed branch
commits for upgrades. Stock releases do not include these changes.

## Team access

- Claim the first administrator using the one-time setup link and an email.
  In Settings → Users, enter a username and a password for a local member.
  Usernames map to username@local.invalid for project membership and audit.
  Google invitations still use real email addresses. Assign roles and share
  only the relevant projects. Do not grant admin solely to connect a provider.
- For personal OpenCode keys, use Settings → Security or the waiting screen.
  Each registration can add one key per supported provider. Account use still
  requires role permission. Administrators manage removal and replacement.
  Interactive Claude and Codex subscriptions still use the administrator's
  Harnesses screen followed by assignment in Users.
- A shared project is a shared Linux security boundary. Separate people into
  private projects using the same Git remote when personal credentials must
  remain private. A Git worktree separates edits, not trust.
- Voice recording is optional. The administrator can configure an OpenAI
  transcription key in Users. Recording sends audio to OpenAI after stop
  and can consume API credits. No keys ship in this branch.

## NVIDIA

Use Settings → Users to add authorized upstream keys in priority order.
Create a named OpenCode login per member using nvidia-team:unique-label
and assign each login to its owner. This label is not an upstream key.
The server checks an active run capability, accepts only Kimi K3.1 Pro,
and forwards the request with its own credential. A 502, 503 or 504 before
streaming permits the next enabled key. A 429 is returned with Retry-After
without switching accounts. No request is replayed after streaming starts.
For a personal NVIDIA key, use the personal form instead.

## Development

Use odoo-review start TASK BASE from a repository inside /workspace to fetch
the base and create a sibling worktree. Stage only the intended files there,
then use odoo-review submit "summary" to commit and push the review branch.
The helper does not merge, deploy, or provision upstream Git permissions.
Enforce base branch protection in the repository. GitHub can use a scoped
GITHUB_TOKEN. CodeCommit uses the configured credential helper with a
path-independent lookup only for the matching AWS HTTPS endpoint.

Remote still discovers non-loopback web listeners. For an existing private
HTTP dev server use odoo-preview PORT 127.0.0.1 or odoo-preview PORT ::1
inside its project. The bridge uses eth0 on the same port. Stop the bridge
when stopping the app. Do not bridge debug, database or control endpoints.
The agent reference describes running the bridge as a transient service.
For a fresh Vite launch set the exact preview host as an allowed host.

## Before inviting users

Exercise a real preview including hot reload on a new LXD workspace, the
provider login and a tool call with a test project, a second member's denied
access, and removal of that member. Check that the unshared preview requires
login. Run infra/tests/odoo/review.sh via Bash and the preview test via
node --test infra/tests/odoo/preview.test.cjs from the repository root.
