-- 0029_incident_latest_update.sql
--
-- A status page shows its open incident as a banner with the newest update
-- under the title, and that text is usually what a visitor came for. The
-- incident row only kept the title, so the page could say that something was
-- wrong but not what. The newest update is stored as plain text beside it, and
-- stays empty for vendors whose adapters do not read updates.

alter table incidents
  add column latest_update    text,
  add column latest_update_at timestamptz;
