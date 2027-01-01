-- +goose Up
ALTER TABLE assertions ADD COLUMN content_locked INTEGER NOT NULL DEFAULT 0 CHECK (content_locked IN (0, 1));
UPDATE assertions
SET content_locked = 1
WHERE is_preferred = 1 OR is_display_name = 1 OR research_status = 'reviewed'
    OR EXISTS (SELECT 1 FROM evidence e WHERE e.project_id = assertions.project_id AND e.assertion_id = assertions.id);

-- +goose StatementBegin
CREATE TRIGGER assertions_remember_evaluation_insert
AFTER INSERT ON assertions
WHEN NEW.is_preferred = 1 OR NEW.is_display_name = 1 OR NEW.research_status = 'reviewed'
BEGIN
    UPDATE assertions SET content_locked = 1 WHERE id = NEW.id;
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER assertions_remember_evaluation_update
AFTER UPDATE OF is_preferred, is_display_name, research_status ON assertions
WHEN OLD.content_locked = 0 AND
    (OLD.is_preferred = 1 OR OLD.is_display_name = 1 OR OLD.research_status = 'reviewed'
    OR NEW.is_preferred = 1 OR NEW.is_display_name = 1 OR NEW.research_status = 'reviewed')
BEGIN
    UPDATE assertions SET content_locked = 1 WHERE id = NEW.id;
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER evidence_remember_evaluation
AFTER INSERT ON evidence
BEGIN
    UPDATE assertions SET content_locked = 1 WHERE project_id = NEW.project_id AND id = NEW.assertion_id AND content_locked = 0;
END;
-- +goose StatementEnd
