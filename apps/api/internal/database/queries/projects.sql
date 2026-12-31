-- name: FindLocalActor :one
SELECT id, state FROM users WHERE local_actor = 1;

-- name: InsertLocalActor :exec
INSERT INTO users (id, display_name, created_at, local_actor)
VALUES (?, 'Lokaler Benutzer', ?, 1);

-- name: ListAccessibleProjects :many
SELECT p.id, p.name, m.role
FROM project_members AS m
JOIN projects AS p ON p.id = m.project_id
WHERE m.user_id = sqlc.arg(actor_id) AND m.project_id > sqlc.arg(after_id)
ORDER BY m.project_id
LIMIT sqlc.arg(page_size);

-- name: ProjectDetails :one
SELECT p.name, p.description, p.focus_person_id, p.created_at,
    (SELECT count(*) FROM persons WHERE project_id = p.id) AS persons,
    (SELECT count(*) FROM families WHERE project_id = p.id) AS families,
    (SELECT count(*) FROM events WHERE project_id = p.id) AS events,
    (SELECT count(*) FROM places WHERE project_id = p.id) AS places,
    (SELECT count(*) FROM sources WHERE project_id = p.id) AS sources,
    (SELECT count(*) FROM notes WHERE project_id = p.id AND state IN ('open', 'in_progress')) AS open_notes
FROM projects AS p WHERE p.id = sqlc.arg(project_id);

-- name: RecentProjectChanges :many
SELECT id, revision, action, created_at,
    CAST(COALESCE(json_extract(change_json, '$.receipt.affected'), '[]') AS TEXT) AS affected
FROM audit_log
WHERE project_id = sqlc.arg(project_id) ORDER BY revision DESC LIMIT 10;

-- name: ProjectFocusExists :one
SELECT CAST(EXISTS (SELECT 1 FROM persons WHERE project_id = sqlc.arg(project_id) AND id = sqlc.arg(person_id)) AS INTEGER);

-- name: ReplaceProjectMetadata :exec
UPDATE projects SET name = ?, description = ?, focus_person_id = ? WHERE id = ?;

-- name: ProjectFileReferences :many
SELECT id FROM media WHERE project_id = sqlc.arg(project_id) ORDER BY id LIMIT 51;
