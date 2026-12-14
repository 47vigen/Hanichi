package teams

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/plan"
)

var (
	errPlanNotReady    = &teamError{409, "plan_not_ready", "پروژه باید برنامه‌ی آماده داشته باشد."}
	errContentNotReady = &teamError{409, "content_not_ready", "همهٔ درس‌ها و تمرین‌های این پروژه باید اول با AI ساخته شوند."}
	errProjectShared   = &teamError{409, "already_shared", "این پروژه قبلاً با تیم به اشتراک گذاشته شده است."}
)

func (s *Service) AddProject(ctx context.Context, teamID, userID, projectID uuid.UUID) (api.TeamProject, error) {
	var out api.TeamProject
	err := s.change(ctx, teamID, userID, func(tx pgx.Tx, q *sqlc.Queries, role string) error {
		if !hasManagementRole(role) {
			return errForbidden
		}
		var err error
		out, err = s.shareProject(ctx, tx, q, teamID, userID, projectID)
		return err
	})
	return out, err
}

func (s *Service) shareProject(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, teamID, userID, projectID uuid.UUID) (api.TeamProject, error) {
	if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: projectID, UserID: userID}); err != nil {
		return api.TeamProject{}, noRows(err, errProject)
	}
	source, err := q.GetPlanByProject(ctx, sqlc.GetPlanByProjectParams{ProjectID: projectID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && source.Status != "ready") {
		return api.TeamProject{}, errPlanNotReady
	}
	if err != nil {
		return api.TeamProject{}, err
	}
	readiness, err := plan.ShareReadiness(ctx, q, userID, projectID)
	if err != nil {
		return api.TeamProject{}, err
	}
	if !readiness.Ready {
		return api.TeamProject{}, errContentNotReady
	}
	shared, err := q.InsertTeamProject(ctx, sqlc.InsertTeamProjectParams{
		TeamID: teamID, ManagerID: userID, ManagerProjectID: projectID, SourcePlanID: source.ID,
	})
	if err != nil {
		return api.TeamProject{}, noRows(err, errProjectShared)
	}
	members, err := q.ListTeamMembers(ctx, teamID)
	if err != nil {
		return api.TeamProject{}, err
	}
	for _, member := range members {
		if member.UserID != userID {
			if _, err := s.copyProject(ctx, tx, q, shared, member.UserID, true); err != nil {
				return api.TeamProject{}, err
			}
		}
	}
	project, err := q.GetProject(ctx, sqlc.GetProjectParams{ID: projectID, UserID: userID})
	if err != nil {
		return api.TeamProject{}, err
	}
	steps, err := q.ListPlanSteps(ctx, sqlc.ListPlanStepsParams{UserID: userID, PlanIds: []uuid.UUID{source.ID}})
	if err != nil {
		return api.TeamProject{}, err
	}
	return api.TeamProject{Id: shared.ID, ManagerProjectId: projectID, MyProjectId: &projectID,
		Title: project.Title, CreatedAt: shared.CreatedAt, TotalSteps: len(steps)}, nil
}

func (s *Service) copyProject(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, shared sqlc.TeamProject, userID uuid.UUID, linked bool) (uuid.UUID, error) {
	projectID, err := q.CloneTeamProject(ctx, sqlc.CloneTeamProjectParams{
		UserID: userID, SourceProjectID: shared.ManagerProjectID,
	})
	if err != nil {
		return uuid.Nil, err
	}
	documents, err := q.CloneTeamSources(ctx, sqlc.CloneTeamSourcesParams{
		ProjectID: projectID, UserID: userID, SourceProjectID: shared.ManagerProjectID, Linked: linked,
	})
	if err != nil {
		return uuid.Nil, err
	}
	planID, err := q.CloneTeamPlan(ctx, sqlc.CloneTeamPlanParams{
		ProjectID: projectID, UserID: userID, SourcePlanID: shared.SourcePlanID,
	})
	if err != nil {
		return uuid.Nil, err
	}
	if err := q.CloneTeamSteps(ctx, sqlc.CloneTeamStepsParams{
		PlanID: planID, UserID: userID, ProjectID: projectID, SourcePlanID: shared.SourcePlanID, Linked: linked,
	}); err != nil {
		return uuid.Nil, err
	}
	sourceIDs := make([]uuid.UUID, len(documents))
	copyIDs := make([]uuid.UUID, len(documents))
	for i, document := range documents {
		sourceIDs[i], copyIDs[i] = document.SourceID, document.CopyID
	}
	if err := q.CloneTeamTasks(ctx, sqlc.CloneTeamTasksParams{
		PlanID: planID, SourcePlanID: shared.SourcePlanID, Linked: linked,
		SourceDocumentIds: sourceIDs, CopyDocumentIds: copyIDs,
	}); err != nil {
		return uuid.Nil, err
	}
	// Generated content is shared: members copy the creator's lessons and exercises instead of generating their own.
	if err := q.CopyTeamLessonContent(ctx, sqlc.CopyTeamLessonContentParams{PlanID: planID, SourcePlanID: shared.SourcePlanID}); err != nil {
		return uuid.Nil, err
	}
	if err := q.CopyTeamExercises(ctx, sqlc.CopyTeamExercisesParams{
		UserID: userID, ProjectID: projectID, PlanID: planID, SourcePlanID: shared.SourcePlanID,
	}); err != nil {
		return uuid.Nil, err
	}
	if linked {
		if err := q.InsertTeamProjectCopy(ctx, sqlc.InsertTeamProjectCopyParams{
			TeamProjectID: shared.ID, TeamID: shared.TeamID, UserID: userID, ProjectID: projectID,
		}); err != nil {
			return uuid.Nil, err
		}
	}
	if s.jobs != nil && !linked {
		if err := jobs.PrefetchLessons(ctx, tx, q, s.jobs, sqlc.LockUpcomingLessonsParams{
			PlanID: planID, UserID: userID, FirstStepOnly: true,
		}); err != nil {
			return uuid.Nil, err
		}
	}
	return projectID, nil
}

func (s *Service) RemoveProject(ctx context.Context, teamID, userID, teamProjectID uuid.UUID) error {
	return s.change(ctx, teamID, userID, func(_ pgx.Tx, q *sqlc.Queries, role string) error {
		if !hasManagementRole(role) {
			return errForbidden
		}
		deleted, err := q.DeleteTeamProject(ctx, sqlc.DeleteTeamProjectParams{TeamID: teamID, ID: teamProjectID})
		if err == nil && deleted == 0 {
			return errProject
		}
		return err
	})
}

func (s *Service) Progress(ctx context.Context, teamID, userID, teamProjectID uuid.UUID) (api.TeamProjectProgress, error) {
	var out api.TeamProjectProgress
	err := s.snapshot(ctx, func(q *sqlc.Queries) error {
		membership, err := q.GetTeamMembership(ctx, sqlc.GetTeamMembershipParams{ID: teamID, UserID: userID})
		if err != nil {
			return noRows(err, errNotFound)
		}
		title, err := q.GetTeamProgressProject(ctx, sqlc.GetTeamProgressProjectParams{TeamID: teamID, ID: teamProjectID})
		if err != nil {
			return noRows(err, errProject)
		}
		visibility := api.TeamVisibility(membership.Team.Visibility)
		rows, err := q.ListTeamProgress(ctx, sqlc.ListTeamProgressParams{
			TeamProjectID: teamProjectID, UserID: userID,
			ShowAll: hasManagementRole(membership.Role) || visibility == api.TeamVisibilityTeam,
		})
		if err != nil {
			return err
		}
		out = api.TeamProjectProgress{TeamProjectId: teamProjectID, Title: title, Visibility: visibility,
			Members: make([]api.MemberProgress, len(rows))}
		projectIDs := make([]uuid.UUID, len(rows))
		memberByProject := make(map[uuid.UUID]int, len(rows))
		for i, row := range rows {
			projectIDs[i] = row.ProjectID
			memberByProject[row.ProjectID] = i
			role := api.TeamRole(row.Role)
			out.Members[i] = api.MemberProgress{
				UserId: row.UserID, Name: row.Name, AvatarKey: textPtr(row.AvatarKey), Role: &role,
				ActiveMinutes7d: int(row.ActiveMinutes7d), ActiveMinutesTotal: int(row.ActiveMinutesTotal),
				QuizAnswered: int(row.Answered), QuizAvgScore: score(row.QuizAvgScore),
				CardsReviewed: int(row.Reviewed), CardRetention: score(row.Retention),
				ExercisesPassed: int(row.Passed), ExerciseAvgScore: score(row.ExerciseAvgScore),
				Steps: []api.MemberStepStatus{},
			}
			if !row.LastActiveAt.Equal(time.Unix(0, 0)) {
				out.Members[i].LastActiveAt = &row.LastActiveAt
			}
		}
		steps, err := q.ListTeamProgressSteps(ctx, projectIDs)
		if err != nil {
			return err
		}
		for _, step := range steps {
			member := &out.Members[memberByProject[step.ProjectID]]
			status := api.Todo
			if step.CompletedAt != nil {
				status = api.Done
				member.CompletedSteps++
			} else if step.Started {
				status = api.InProgress
			}
			member.TotalSteps++
			member.Steps = append(member.Steps, api.MemberStepStatus{
				StepId: step.ID, Position: int(step.Position), Title: step.Title, Status: status, CompletedAt: step.CompletedAt,
			})
		}
		return nil
	})
	return out, err
}

func score(value float32) *float32 {
	if value < 0 {
		return nil
	}
	return &value
}
