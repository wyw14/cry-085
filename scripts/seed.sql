INSERT INTO organizations (id, name, owner_id)
VALUES ('org-demo', 'Platform Engineering', 'user-owner')
ON CONFLICT (id) DO NOTHING;
INSERT INTO repositories (id, organization_id, name, default_branch, connected)
VALUES ('repo-demo', 'org-demo', 'workflow-demo', 'main', true)
ON CONFLICT (id) DO NOTHING;
