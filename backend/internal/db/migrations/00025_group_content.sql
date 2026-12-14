-- +goose Up
-- Group content is generated once, by the creator. Member copies that follow a shared task
-- (plan_tasks.team_task_id) receive the creator's lesson and exercise instead of generating their own.

-- +goose StatementBegin
CREATE FUNCTION propagate_lesson_to_copies() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE plan_tasks c
    SET lesson_status = 'ready', lesson_content = NEW.lesson_content, lesson_error = NULL,
        lesson_updated_at = clock_timestamp()
    WHERE c.team_task_id = NEW.id AND c.kind = 'lesson';
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER plan_tasks_propagate_lesson
AFTER UPDATE OF lesson_status, lesson_content ON plan_tasks
FOR EACH ROW
WHEN (NEW.lesson_status = 'ready' AND NEW.lesson_content IS NOT NULL
      AND (OLD.lesson_status IS DISTINCT FROM NEW.lesson_status OR OLD.lesson_content IS DISTINCT FROM NEW.lesson_content))
EXECUTE FUNCTION propagate_lesson_to_copies();

-- +goose StatementBegin
CREATE FUNCTION propagate_exercise_to_copies() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO code_exercises (user_id, project_id, task_id, input, status, title, prompt, language, starter_code,
                                tests, hints, solution, concept_key, concept_title)
    SELECT c.user_id, p.project_id, c.id, NEW.input, NEW.status, NEW.title, NEW.prompt, NEW.language,
           NEW.starter_code, NEW.tests, NEW.hints, NEW.solution, NEW.concept_key, NEW.concept_title
    FROM plan_tasks c JOIN plans p ON p.id = c.plan_id
    WHERE c.team_task_id = NEW.task_id AND c.kind = 'exercise'
    ON CONFLICT (task_id) WHERE task_id IS NOT NULL DO UPDATE
    SET input = excluded.input, status = excluded.status, title = excluded.title, prompt = excluded.prompt,
        language = excluded.language, starter_code = excluded.starter_code, tests = excluded.tests,
        hints = excluded.hints, solution = excluded.solution, concept_key = excluded.concept_key,
        concept_title = excluded.concept_title, error = NULL, solution_revealed_at = NULL,
        attempt_at = clock_timestamp();
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER code_exercises_propagate_insert
AFTER INSERT ON code_exercises
FOR EACH ROW
WHEN (NEW.task_id IS NOT NULL AND NEW.status IN ('ready', 'not_applicable'))
EXECUTE FUNCTION propagate_exercise_to_copies();

CREATE TRIGGER code_exercises_propagate_update
AFTER UPDATE ON code_exercises
FOR EACH ROW
WHEN (NEW.task_id IS NOT NULL AND NEW.status IN ('ready', 'not_applicable')
      AND (OLD.status IS DISTINCT FROM NEW.status OR OLD.attempt_at IS DISTINCT FROM NEW.attempt_at))
EXECUTE FUNCTION propagate_exercise_to_copies();

-- Backfill: team projects shared before this migration. Linked member tasks that have no lesson yet
-- take the manager's ready lesson; linked exercise tasks without an exercise take the manager's finished one.
UPDATE plan_tasks c
SET lesson_status = 'ready', lesson_content = src.lesson_content, lesson_error = NULL, lesson_updated_at = clock_timestamp()
FROM plan_tasks src
WHERE c.team_task_id = src.id AND c.kind = 'lesson' AND c.lesson_status <> 'ready'
  AND src.lesson_status = 'ready' AND src.lesson_content IS NOT NULL;

INSERT INTO code_exercises (user_id, project_id, task_id, input, status, title, prompt, language, starter_code,
                            tests, hints, solution, concept_key, concept_title)
SELECT c.user_id, p.project_id, c.id, e.input, e.status, e.title, e.prompt, e.language, e.starter_code,
       e.tests, e.hints, e.solution, e.concept_key, e.concept_title
FROM plan_tasks c
JOIN plans p ON p.id = c.plan_id
JOIN code_exercises e ON e.task_id = c.team_task_id AND e.status IN ('ready', 'not_applicable')
WHERE c.kind = 'exercise'
ON CONFLICT (task_id) WHERE task_id IS NOT NULL DO NOTHING;

-- +goose Down
DROP TRIGGER code_exercises_propagate_update ON code_exercises;
DROP TRIGGER code_exercises_propagate_insert ON code_exercises;
DROP FUNCTION propagate_exercise_to_copies();
DROP TRIGGER plan_tasks_propagate_lesson ON plan_tasks;
DROP FUNCTION propagate_lesson_to_copies();
