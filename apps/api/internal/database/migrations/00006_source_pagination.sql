-- +goose Up
-- These keyset paths order by the linked object's UUID across holdings or text editions.
CREATE INDEX citations_by_source_id ON citations (project_id, source_id, id);
CREATE INDEX evidence_by_citation_assertion ON evidence (project_id, citation_id, assertion_id);

-- +goose Down
DROP INDEX evidence_by_citation_assertion;
DROP INDEX citations_by_source_id;
