# cPanel deployment assessment

Before choosing cPanel, obtain written confirmation that the provider supports:

- long-running Go applications;
- a supported Node.js version and persistent Nuxt server processes;
- process restart management after crashes and host reboots;
- reverse-proxy rules for `/api/*`, `/admin/*`, and public Nuxt SSR traffic;
- environment variables and private writable storage;
- PostgreSQL and scheduled backup jobs.

Ordinary PHP-only cPanel hosting cannot run this Gin and Nuxt SSR architecture correctly.

If any requirement is unavailable, use a VPS or Docker-capable managed host. A static Nuxt build is an alternative only if Kadi Labs accepts that published CMS changes will require a frontend rebuild and that server-rendered preview and other dynamic behavior may be reduced. Do not expose Gin on an unmanaged high port as a substitute for a supported reverse proxy.
