# Code Server behind an outer Caddy host

Use this overlay only when Caddy runs outside the Remote LXD host. The standard
installer already configures application routes. Leave the main site and explicit
Odoo preview sites in place.

1. Inside the Remote host, render the existing
   `backend/cmd/infra/templates/lxd-resolved.conf.tmpl` with the inner LXD
   bridge IPv4 address and public hostname into
   `/etc/systemd/resolved.conf.d/lxd.conf`. Restart systemd-resolved and
   check that `getent hosts PROJECT.lxd` returns the project's container IP.
2. From the outer host, check `http://REMOTE/internal/tls-ask?domain=code--PROJECT.DOMAIN`
   for a running installation (200) and a nonexistent project (404). Keep
   the listener private. Block external access to /internal on the main site.
3. Copy ide.caddy to /etc/caddy/ide.caddy. Merge the following global option
   into the outer Caddyfile and add the import at site level. Substitute
   DOMAIN with the Remote hostname and REMOTE with its private IP:port.

       {
           on_demand_tls {
               ask http://REMOTE/internal/tls-ask
           }
       }
       import /etc/caddy/ide.caddy DOMAIN REMOTE

4. Back up the original file. Remove superseded per-project IDE blocks.
   Validate the new Caddyfile and reload Caddy. Restore the backup and reload
   if verification fails. Existing explicit preview sites take precedence.
5. Point a DNS-only wildcard A record under DOMAIN at the outer host.
   Keep existing explicit records. Verify that an anonymous visit redirects
   to Remote, then open the IDE with a project member and check the file tree.
   Future projects need a running Code Server installation. They need no
   individual DNS record, proxy device or Caddy reload.
