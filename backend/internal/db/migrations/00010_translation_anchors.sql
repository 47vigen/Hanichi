-- +goose Up
ALTER TABLE annotations
    ADD COLUMN translation_lang text,
    ADD CONSTRAINT annotations_translation_source CHECK (
        translation_lang IS NULL OR (task_id IS NULL AND translation_lang IN ('fa', 'en'))
    ),
    ALTER COLUMN exact DROP NOT NULL,
    ALTER COLUMN start_offset DROP NOT NULL,
    ALTER COLUMN end_offset DROP NOT NULL,
    ADD CONSTRAINT annotations_selector CHECK (
        num_nonnulls(exact, start_offset, end_offset) = 3
        OR (kind = 'note' AND num_nonnulls(exact, prefix, suffix, start_offset, end_offset) = 0)
    );

ALTER TABLE doc_questions
    ADD COLUMN translation_lang text,
    ADD CONSTRAINT doc_questions_translation_source CHECK (
        translation_lang IS NULL OR (task_id IS NULL AND translation_lang IN ('fa', 'en'))
    );

-- +goose Down
-- The previous schema cannot represent translation anchors or free notes.
DELETE FROM doc_questions WHERE translation_lang IS NOT NULL;
ALTER TABLE doc_questions
    DROP CONSTRAINT doc_questions_translation_source,
    DROP COLUMN translation_lang;

DELETE FROM annotations WHERE translation_lang IS NOT NULL OR exact IS NULL;
ALTER TABLE annotations
    DROP CONSTRAINT annotations_translation_source,
    DROP COLUMN translation_lang,
    DROP CONSTRAINT annotations_selector,
    ALTER COLUMN exact SET NOT NULL,
    ALTER COLUMN start_offset SET NOT NULL,
    ALTER COLUMN end_offset SET NOT NULL;
