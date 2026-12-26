## Remote development tools for odoo-iner

Every chat in this workspace can use the following commands directly in Workspace mode. Stay in the normal sandbox. Run them sequentially and wait for RESULT=success. A failure or timeout requires investigation.

- `remote-dev check` verifies disposable PostgreSQL, an offline Python environment, headless Chrome JS, Odoo import and HTML to PDF to text.
- `remote-dev github` reads the two branch hashes from the canonical GitHub repo. It does not sync files or grant push access.
- `remote-dev test` installs both Iner addons in a fresh test database, runs two focused purchase and POS tests and exercises both upgrades. This is smoke coverage only.
- `remote-dev suite` runs the Iner Python module tests. `remote-dev ui` requests the POS HOOT tests. Inspect actual counts and failures before claiming coverage.
- `remote-dev venv` creates an ephemeral offline Python environment in the current chat's temporary directory and prints its path. Use its bin/python and pip with --no-index. Ask the operator to stage additional reviewed wheels for new dependencies.

Test jobs see the current development files, including pending edits. They cannot deploy, write back to source or reuse the running Odoo database. Use the existing run-odoo instructions for an authorized start or health check. Never change sandbox mode, install global packages, access host credentials or open database ports to work around failures.
