CREATE TABLE IF NOT EXISTS organizations (
  id text PRIMARY KEY,
  name text NOT NULL,
  owner_id text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS repositories (
  id text PRIMARY KEY,
  organization_id text NOT NULL REFERENCES organizations(id),
  name text NOT NULL,
  default_branch text NOT NULL,
  version bigint NOT NULL DEFAULT 1,
  connected boolean NOT NULL DEFAULT false,
  UNIQUE (organization_id, name)
);
CREATE TABLE IF NOT EXISTS workflow_templates (
  id text PRIMARY KEY,
  name text NOT NULL,
  kind text NOT NULL,
  version integer NOT NULL,
  definition jsonb NOT NULL,
  published_at timestamptz,
  UNIQUE (name, version)
);
CREATE TABLE IF NOT EXISTS audit_events (
  id text PRIMARY KEY,
  actor_id text NOT NULL,
  source text NOT NULL,
  action text NOT NULL,
  reason text NOT NULL,
  before_state jsonb NOT NULL,
  after_state jsonb NOT NULL,
  occurred_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_repositories_org ON repositories(organization_id, id);
CREATE INDEX IF NOT EXISTS idx_audits_actor_time ON audit_events(actor_id, occurred_at DESC);
