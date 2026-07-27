# VPS deployment

Use Ubuntu LTS or another maintained Linux distribution. Create a non-root deployment account, enable unattended security updates, restrict SSH to keys, enable a firewall for SSH/HTTP/HTTPS, and install Docker from its official repository.

Point DNS to the VPS and place the application behind TLS. Store `.env` outside source control with mode `0600`. Create encrypted off-host backups before every release.

Deploy with the Docker procedure in `deployment-docker.md`. If running processes directly, use separate systemd services for Gin and Nuxt with restart policies, resource limits, read-only application directories, and a writable private media directory. Run migrations as a one-shot deployment task. Never run either public process as root.

Validate health, readiness, login, inquiry submission, a private CV download with an authorized account, sitemap, robots, and representative SSR pages after each release. Retain the previous container images until the validation window closes.
