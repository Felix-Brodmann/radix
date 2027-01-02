-- name: ActiveUser :one
SELECT id FROM users WHERE id = ? AND state = 'active';

-- name: ProjectAccess :one
SELECT p.revision, m.role
FROM projects AS p
JOIN project_members AS m ON m.project_id = p.id
JOIN users AS u ON u.id = m.user_id AND u.state = 'active'
WHERE p.id = sqlc.arg(project_id) AND u.id = sqlc.arg(actor_id);

-- name: UpdateProjectRevisionCAS :execrows
UPDATE projects
SET revision = revision + 1
WHERE id = sqlc.arg(project_id) AND revision = sqlc.arg(expected_revision);

-- name: InsertAuditLog :exec
INSERT INTO audit_log
    (project_id, id, revision, actor_user_id, action, reason, operation_id, affected_ids, change_json, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: InsertProjectRecord :exec
INSERT INTO projects (id, name, description, created_at)
VALUES (?, ?, ?, ?);

-- name: InsertProjectOwner :exec
INSERT INTO project_members (project_id, user_id, role, created_at)
VALUES (?, ?, 'owner', ?);

-- name: DeleteProjectRecord :execrows
DELETE FROM projects WHERE id = sqlc.arg(project_id) AND revision = sqlc.arg(expected_revision);

-- name: EnsureLocalUser :exec
INSERT INTO users (id, display_name, created_at)
VALUES (sqlc.arg(id), 'Lokaler Benutzer', sqlc.arg(created_at))
ON CONFLICT(id) DO NOTHING;
