# Backup and recovery

Back up PostgreSQL daily with `pg_dump --format=custom`, retain daily copies for 14 days, weekly copies for 8 weeks, and monthly copies for 12 months unless the approved retention policy differs. Encrypt backups in transit and at rest and replicate them to a separate account or region.

Back up public media and private CV objects with versioning. Private application media must retain the same access restrictions in the backup system. Store environment secrets in a secrets manager with recovery access protected by MFA; never place plaintext secrets in database or media archives.

Quarterly, restore the database and media into an isolated environment, run migrations, compare record and object counts, exercise login and downloads, and record recovery time and recovery point results.

Recovery order:

1. Freeze writes and record the incident time.
2. Provision clean infrastructure and least-privilege credentials.
3. Restore PostgreSQL, then media, then secrets.
4. Deploy the matching application release and run only pending migrations.
5. Validate integrity, permissions, public routes and private downloads.
6. Change DNS or routing after approval.

Application rollback uses the previous immutable images. Database rollback should normally use forward corrective migrations; restore from backup when a destructive migration cannot safely be reversed.
