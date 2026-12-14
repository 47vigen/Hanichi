-- +goose Up
ALTER TABLE annotations
    ALTER COLUMN document_id DROP NOT NULL,
    ADD COLUMN task_id uuid REFERENCES plan_tasks (id) ON DELETE CASCADE,
    ADD CONSTRAINT annotations_one_source CHECK (num_nonnulls(document_id, task_id) = 1);
CREATE INDEX annotations_task_idx ON annotations (task_id, user_id, start_offset, created_at, id)
    WHERE task_id IS NOT NULL;

ALTER TABLE doc_questions
    ALTER COLUMN document_id DROP NOT NULL,
    ADD COLUMN task_id uuid REFERENCES plan_tasks (id) ON DELETE CASCADE,
    ADD CONSTRAINT doc_questions_one_source CHECK (num_nonnulls(document_id, task_id) = 1);
CREATE INDEX doc_questions_task_idx ON doc_questions (task_id, user_id, created_at DESC, id)
    WHERE task_id IS NOT NULL;

-- +goose Down
-- The previous schema has no way to represent lesson entries.
DELETE FROM doc_questions WHERE task_id IS NOT NULL;
DROP INDEX doc_questions_task_idx;
ALTER TABLE doc_questions
    DROP CONSTRAINT doc_questions_one_source,
    DROP COLUMN task_id,
    ALTER COLUMN document_id SET NOT NULL;

DELETE FROM annotations WHERE task_id IS NOT NULL;
DROP INDEX annotations_task_idx;
ALTER TABLE annotations
    DROP CONSTRAINT annotations_one_source,
    DROP COLUMN task_id,
    ALTER COLUMN document_id SET NOT NULL;
