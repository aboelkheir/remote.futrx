# Odoo 20 development preview

The Remote project slug is `odoo-20`. Sign in to Remote before opening a preview, then sign in to Odoo. Each preview has a separate Odoo session and filestore.

| Setting | Development | Main |
| --- | --- | --- |
| Preview | [Development](https://odoo-20--8070.dev.odoo.abudesigns.com/odoo) | [Main](https://odoo-20--8069.dev.odoo.abudesigns.com/odoo) |
| Checkout | `/workspace/.review/dev-runtime` | `/workspace` |
| Branch | `development` | `main` |
| Service | `odoo20-dev` | `odoo20` |
| Config | `/etc/odoo20-dev.conf` | `/etc/odoo20.conf` |
| OS and PostgreSQL role | `odoo_dev` | `odoo` |
| Database | `odoo20_dev` | `odoo20` |
| Data directory | `/var/lib/odoo20-dev` | `/var/lib/odoo` |
| LXD proxy | `odoo-dev-web` on 18070 | `odoo-web` on 18069 |

The development worktree shares Git history with /workspace. The older .review/development directory belongs to another clone. Preserve the active worktree when cleaning review files. Keep the Odoo submodule at the revision recorded in the target branch.

## Check the preview

Run these commands inside the project container.

```sh
git -C /workspace/.review/dev-runtime status --short --branch
git -C /workspace/.review/dev-runtime submodule status odoo
systemctl is-active odoo20-dev
runuser -u odoo_dev -- psql odoo20_dev -Atc "SELECT value FROM ir_config_parameter WHERE key='database.is_neutralized'"
curl -fsS http://127.0.0.1:8070/web/login | grep -i 'database neutralized'
```

Development started from a paired database and filestore backup. Keep the exact database filter, peer authentication, separate role, disabled cron threads and neutralized mail servers. Run Odoo neutralization again after restoring a new copy, reset the database identifiers and base URL, and verify the isolation checks before allowing access. Caddy must enforce Remote authentication and block database management paths. Keep Odoo bound to loopback.

## Change control

The project instructions in /workspace/AGENTS.md are read on each run. Preserve them across checkout changes. The platform template is embedded at build time. A request to push code authorizes neither a merge nor a deployment. Check the explicit target before acting. For schema changes take and verify a fresh paired backup of the selected database and filestore. Use the matching account and configuration, then check the module state, logs and login page. Never copy development data back to main as part of a release.

Before replacing the project container, back up both databases and filestores, service units, configs, PostgreSQL access rules and worktrees. Restore the private proxy devices and verify each preview independently. Keep all backups and credentials outside the repository.
