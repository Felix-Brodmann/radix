-- name: InsertPlace :exec
INSERT INTO places (project_id, id, kind, latitude, longitude, accuracy_m) VALUES (?, ?, ?, ?, ?, ?);

-- name: ReadPlace :one
SELECT * FROM places WHERE project_id = ? AND id = ?;

-- name: ReplacePlace :exec
UPDATE places SET kind = ?, latitude = ?, longitude = ?, accuracy_m = ? WHERE project_id = ? AND id = ?;

-- name: RemovePlace :exec
DELETE FROM places WHERE project_id = ? AND id = ?;

-- name: PlaceCounts :one
SELECT (SELECT count(*) FROM place_names n WHERE n.project_id = sqlc.arg(project_id) AND n.place_id = sqlc.arg(place_id)) AS name_count,
       (SELECT count(*) FROM place_hierarchies h WHERE h.project_id = sqlc.arg(project_id) AND h.child_id = sqlc.arg(place_id)) AS hierarchy_count;

-- name: PagePlaces :many
SELECT * FROM places WHERE project_id = sqlc.arg(project_id) AND id > sqlc.arg(after_id)
ORDER BY id LIMIT sqlc.arg(page_size);

-- name: SearchPlaces :many
WITH matches AS (
    SELECT DISTINCT n.place_id FROM place_names n WHERE n.project_id = sqlc.arg(project_id)
        AND n.search_key >= sqlc.arg(prefix) AND n.search_key < sqlc.arg(prefix_end)
        AND n.place_id > sqlc.arg(after_id)
    ORDER BY n.place_id LIMIT sqlc.arg(page_size)
)
SELECT p.* FROM matches m JOIN places p ON p.project_id = sqlc.arg(project_id) AND p.id = m.place_id ORDER BY p.id;

-- name: InsertPlaceName :exec
INSERT INTO place_names (project_id, id, place_id, name, search_key, kind, language, script, date_id)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ReadPlaceName :one
SELECT * FROM place_names WHERE project_id = ? AND place_id = ? AND id = ?;

-- name: PagePlaceNames :many
SELECT * FROM place_names WHERE project_id = sqlc.arg(project_id) AND place_id = sqlc.arg(place_id)
    AND id > sqlc.arg(after_id) ORDER BY id LIMIT sqlc.arg(page_size);

-- name: ReplacePlaceName :exec
UPDATE place_names SET name = ?, search_key = ?, kind = ?, language = ?, script = ?, date_id = ?
WHERE project_id = ? AND place_id = ? AND id = ?;

-- name: RemovePlaceName :exec
DELETE FROM place_names WHERE project_id = ? AND place_id = ? AND id = ?;

-- name: ClearPlaceNameDisplay :exec
UPDATE place_names SET is_display = 0 WHERE project_id = ? AND place_id = ? AND is_display = 1;

-- name: SetPlaceNameDisplay :exec
UPDATE place_names SET is_display = 1 WHERE project_id = ? AND place_id = ? AND id = ?;

-- name: PlaceDependencies :many
WITH blockers AS (
    SELECT 'place_name' AS kind, n.id FROM place_names n WHERE n.project_id = sqlc.arg(project_id) AND n.place_id = sqlc.arg(place_id)
    UNION SELECT 'assertion', a.id FROM assertions a WHERE a.project_id = sqlc.arg(project_id) AND a.place_id = sqlc.arg(place_id)
    UNION SELECT 'place_hierarchy', h.id FROM place_hierarchies h WHERE h.project_id = sqlc.arg(project_id) AND h.child_id = sqlc.arg(place_id)
    UNION SELECT 'place_hierarchy', h.id FROM place_hierarchies h WHERE h.project_id = sqlc.arg(project_id) AND h.parent_id = sqlc.arg(place_id)
    UNION SELECT 'citation', c.context_citation_id FROM citation_context c WHERE c.project_id = sqlc.arg(project_id) AND c.place_id = sqlc.arg(place_id)
    UNION SELECT 'note', n.linked_note_id FROM note_links n WHERE n.project_id = sqlc.arg(project_id) AND n.place_id = sqlc.arg(place_id)
    UNION SELECT 'external_identifier', x.id FROM external_identifiers x WHERE x.project_id = sqlc.arg(project_id) AND x.place_id = sqlc.arg(place_id)
)
SELECT kind, id FROM blockers ORDER BY kind, id LIMIT 51;

-- name: PlaceNameDependencies :many
SELECT DISTINCT c.context_citation_id FROM citation_context c
WHERE c.project_id = ? AND c.place_name_id = ? ORDER BY c.context_citation_id LIMIT 51;

-- name: CurrentPlaceNameDisplay :one
SELECT id FROM place_names WHERE project_id = ? AND place_id = ? AND is_display = 1;
