package teams

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/chat"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/comments"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/notifications"
)

func (e groupEnv) join(t *testing.T, teamID, user uuid.UUID) {
	t.Helper()
	if _, err := e.svc.JoinGroup(e.ctx, teamID, user); err != nil {
		t.Fatal(err)
	}
}

func wantStatus(t *testing.T, err error, statusOf func(error) (int, string), status int, code string) {
	t.Helper()
	if got, gotCode := statusOf(err); got != status || (code != "" && gotCode != code) {
		t.Fatalf("want %d %s, got %d %s (%v)", status, code, got, gotCode, err)
	}
}

func TestChatDirectNeedsSharedGroupAndGroupAccessFollowsMembership(t *testing.T) {
	e := newGroupEnv(t)
	owner, a, b, c, d := e.user(t, "o@example.com"), e.user(t, "a@example.com"), e.user(t, "b@example.com"),
		e.user(t, "c@example.com"), e.user(t, "d@example.com")
	g := e.group(t, owner, "Chat group", api.Public, false)
	e.join(t, g.Id, a)
	e.join(t, g.Id, b)
	svc := chat.NewService(e.pool)

	_, err := svc.OpenDirect(e.ctx, c, a)
	wantStatus(t, err, chat.StatusOf, 403, "no_shared_group")
	_, err = svc.OpenDirect(e.ctx, a, a)
	wantStatus(t, err, chat.StatusOf, 400, "")
	_, err = svc.OpenDirect(e.ctx, a, uuid.New())
	wantStatus(t, err, chat.StatusOf, 404, "")

	direct, err := svc.OpenDirect(e.ctx, a, b)
	if err != nil || direct.Kind != api.Direct || direct.Peer == nil || direct.Peer.UserId != b || direct.TeamId != nil {
		t.Fatalf("direct = %+v, %v", direct, err)
	}
	again, err := svc.OpenDirect(e.ctx, b, a)
	if err != nil || again.Id != direct.Id {
		t.Fatalf("the pair must share one conversation: %+v %v", again, err)
	}

	contacts, err := svc.Contacts(e.ctx, a)
	if err != nil || len(contacts) != 2 {
		t.Fatalf("contacts = %+v, %v", contacts, err)
	}
	raw, _ := json.Marshal(contacts)
	if strings.Contains(string(raw), "@example.com") {
		t.Fatalf("contacts leak an email: %s", raw)
	}
	if none, _ := svc.Contacts(e.ctx, c); len(none) != 0 {
		t.Fatalf("a user without groups has contacts: %+v", none)
	}

	// Group conversations exist for every group, empty or not; direct ones only once they have messages.
	list, err := svc.ListConversations(e.ctx, a)
	if err != nil || len(list) != 1 || list[0].Kind != api.Group || list[0].Title != g.Name ||
		list[0].TeamId == nil || *list[0].TeamId != g.Id {
		t.Fatalf("conversations before any message = %+v, %v", list, err)
	}
	groupConv := list[0].Id

	if _, err := svc.Send(e.ctx, b, direct.Id, api.ChatMessageInput{Text: "   "}); err == nil {
		t.Fatal("blank message accepted")
	} else {
		wantStatus(t, err, chat.StatusOf, 400, "invalid_message")
	}
	clientID := "tmp-1"
	sent, err := svc.Send(e.ctx, b, direct.Id, api.ChatMessageInput{Text: "  سلام  ", ClientId: &clientID})
	if err != nil || sent.Text != "سلام" || !sent.Mine || sent.Sender.UserId != b {
		t.Fatalf("sent = %+v, %v", sent, err)
	}
	list, err = svc.ListConversations(e.ctx, a)
	if err != nil || len(list) != 2 || list[0].Id != direct.Id || list[0].UnreadCount != 1 ||
		list[0].LastMessage == nil || list[0].LastMessage.Text != "سلام" || list[0].LastMessage.Mine {
		t.Fatalf("conversations after a message = %+v, %v", list, err)
	}
	counts, err := notifications.Counts(e.ctx, e.pool, a)
	if err != nil || counts.Chat != 1 {
		t.Fatalf("a counts = %+v, %v", counts, err)
	}
	if mine, _ := notifications.Counts(e.ctx, e.pool, b); mine.Chat != 0 {
		t.Fatalf("the sender's own message counts as unread: %+v", mine)
	}
	if err := svc.MarkRead(e.ctx, a, direct.Id); err != nil {
		t.Fatal(err)
	}
	if counts, _ = notifications.Counts(e.ctx, e.pool, a); counts.Chat != 0 {
		t.Fatalf("a counts after read = %+v", counts)
	}
	wantStatus(t, svc.MarkRead(e.ctx, c, direct.Id), chat.StatusOf, 404, "")

	// Leaving the shared group ends direct messaging in both directions.
	teamsSvc := e.svc
	if err := teamsSvc.RemoveMember(e.ctx, g.Id, b, b); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Send(e.ctx, b, direct.Id, api.ChatMessageInput{Text: "هنوز هستم؟"})
	wantStatus(t, err, chat.StatusOf, 403, "no_shared_group")
	_, err = svc.Send(e.ctx, a, direct.Id, api.ChatMessageInput{Text: "جواب"})
	wantStatus(t, err, chat.StatusOf, 403, "no_shared_group")
	_, err = svc.OpenDirect(e.ctx, a, b)
	wantStatus(t, err, chat.StatusOf, 403, "no_shared_group")

	// Group conversation: participants are the current members.
	if _, err := svc.Send(e.ctx, a, groupConv, api.ChatMessageInput{Text: "به همه"}); err != nil {
		t.Fatal(err)
	}
	for _, outsider := range []uuid.UUID{b, c} {
		_, err = svc.GetConversation(e.ctx, outsider, groupConv)
		wantStatus(t, err, chat.StatusOf, 404, "")
		_, err = svc.Messages(e.ctx, outsider, groupConv, nil, nil)
		wantStatus(t, err, chat.StatusOf, 404, "")
		_, err = svc.Send(e.ctx, outsider, groupConv, api.ChatMessageInput{Text: "من هم"})
		wantStatus(t, err, chat.StatusOf, 404, "")
	}
	e.join(t, g.Id, b)
	if _, err := svc.GetConversation(e.ctx, b, groupConv); err != nil {
		t.Fatalf("rejoined member lost access: %v", err)
	}

	// Delete: authors delete their own, group managers any, other members nothing.
	mA, _ := svc.Send(e.ctx, a, groupConv, api.ChatMessageInput{Text: "پیام a"})
	mB, _ := svc.Send(e.ctx, b, groupConv, api.ChatMessageInput{Text: "پیام b"})
	wantStatus(t, svc.DeleteMessage(e.ctx, b, mA.Id), chat.StatusOf, 403, "forbidden")
	wantStatus(t, svc.DeleteMessage(e.ctx, c, mA.Id), chat.StatusOf, 404, "")
	if err := svc.DeleteMessage(e.ctx, owner, mB.Id); err != nil {
		t.Fatalf("owner could not delete: %v", err)
	}
	if err := svc.DeleteMessage(e.ctx, a, mA.Id); err != nil {
		t.Fatalf("author could not delete: %v", err)
	}
	wantStatus(t, svc.DeleteMessage(e.ctx, a, mA.Id), chat.StatusOf, 404, "")
	page, err := svc.Messages(e.ctx, owner, groupConv, nil, nil)
	if err != nil || len(page.Items) != 1 || page.Items[0].Text != "به همه" {
		t.Fatalf("messages after deletes = %+v, %v", page, err)
	}
	if direct.Kind == "" || len(page.Items) == 0 {
		t.Fatal("unexpected")
	}

	// Paging backwards with `before`.
	for i := 0; i < 4; i++ {
		if _, err := svc.Send(e.ctx, owner, groupConv, api.ChatMessageInput{Text: strings.Repeat("x", i+1)}); err != nil {
			t.Fatal(err)
		}
	}
	two := 2
	first, err := svc.Messages(e.ctx, owner, groupConv, nil, &two)
	if err != nil || len(first.Items) != 2 || first.NextBefore == nil || first.Items[0].Text != "xxxx" {
		t.Fatalf("first page = %+v, %v", first, err)
	}
	second, err := svc.Messages(e.ctx, owner, groupConv, first.NextBefore, &two)
	if err != nil || len(second.Items) != 2 || second.Items[0].Text != "xx" {
		t.Fatalf("second page = %+v, %v", second, err)
	}

	// 30 messages per minute per user.
	e.join(t, g.Id, d)
	for i := 0; i < 30; i++ {
		if _, err := svc.Send(e.ctx, d, groupConv, api.ChatMessageInput{Text: "پیام"}); err != nil {
			t.Fatalf("message %d: %v", i, err)
		}
	}
	_, err = svc.Send(e.ctx, d, groupConv, api.ChatMessageInput{Text: "اضافه"})
	wantStatus(t, err, chat.StatusOf, 429, "quota_exceeded")

	// Deleting the group deletes its conversation.
	if err := e.svc.Delete(e.ctx, g.Id, owner); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, "SELECT count(*) FROM conversations WHERE team_id = $1", g.Id); n != 0 {
		t.Fatalf("conversation outlived its group: %d", n)
	}
}

func (e groupEnv) stepOf(t *testing.T, user uuid.UUID) (step, project uuid.UUID) {
	t.Helper()
	if err := e.pool.QueryRow(e.ctx, `SELECT s.id, pl.project_id FROM plan_steps s JOIN plans pl ON pl.id = s.plan_id
		WHERE s.user_id = $1`, user).Scan(&step, &project); err != nil {
		t.Fatal(err)
	}
	return step, project
}

func (e groupEnv) notified(t *testing.T, user uuid.UUID, kind api.NotificationKind) int {
	t.Helper()
	return e.count(t, "SELECT count(*) FROM notifications WHERE user_id = $1 AND kind = $2", user, string(kind))
}

func commentTexts(list []api.StepComment) []string {
	out := make([]string, len(list))
	for i, c := range list {
		out[i] = c.Text
	}
	return out
}

func TestStepCommentVisibilityMatrix(t *testing.T) {
	e := newGroupEnv(t)
	owner, x, y, outsider := e.user(t, "m@example.com"), e.user(t, "x@example.com"), e.user(t, "y@example.com"), e.user(t, "z@example.com")
	g := e.group(t, owner, "Comment group", api.Public, true)
	e.join(t, g.Id, x)
	e.join(t, g.Id, y)
	svc := comments.NewService(e.pool)
	ownerStep, ownerProject := e.stepOf(t, owner)
	xStep, xProject := e.stepOf(t, x)
	yStep, yProject := e.stepOf(t, y)

	everyone, question := api.Comment, api.Question
	open, managers := api.CommentVisibilityEveryone, api.CommentVisibilityManagers
	c1, err := svc.Create(e.ctx, x, xStep, api.StepCommentInput{Text: "برای همه", Kind: &everyone, Visibility: &open})
	if err != nil || c1.StepId != xStep || !c1.Mine || !c1.CanModerate {
		t.Fatalf("c1 = %+v, %v", c1, err)
	}
	c2, err := svc.Create(e.ctx, x, xStep, api.StepCommentInput{Text: "فقط مدیر", Kind: &question, Visibility: &managers})
	if err != nil {
		t.Fatal(err)
	}

	// A member sees the everyone-comments of others on the shared step through their own copy.
	got, err := svc.List(e.ctx, y, yStep)
	if err != nil || len(got) != 1 || got[0].Id != c1.Id || got[0].StepId != yStep || got[0].Mine || got[0].CanModerate ||
		got[0].Author.UserId != x {
		t.Fatalf("y list = %+v, %v", got, err)
	}
	for _, viewer := range []struct {
		user uuid.UUID
		step uuid.UUID
		name string
	}{{x, xStep, "x"}, {owner, ownerStep, "owner"}} {
		list, err := svc.List(e.ctx, viewer.user, viewer.step)
		if err != nil || len(list) != 2 {
			t.Fatalf("%s list = %v, %v", viewer.name, commentTexts(list), err)
		}
		if viewer.user == owner && (!list[0].CanModerate || !list[1].CanModerate || list[0].StepId != ownerStep) {
			t.Fatalf("owner must moderate and see their own step id: %+v", list)
		}
	}

	// Replies inherit visibility; the parent must be visible to the replier and top-level.
	reply, err := svc.Create(e.ctx, y, yStep, api.StepCommentInput{Text: "پاسخ y", ParentId: &c1.Id})
	if err != nil || reply.ParentId == nil || *reply.ParentId != c1.Id || reply.Visibility != api.CommentVisibilityEveryone {
		t.Fatalf("reply = %+v, %v", reply, err)
	}
	managerReply, err := svc.Create(e.ctx, owner, ownerStep, api.StepCommentInput{Text: "پاسخ مدیر", ParentId: &c2.Id, Visibility: &open})
	if err != nil || managerReply.Visibility != api.CommentVisibilityManagers {
		t.Fatalf("manager reply must inherit managers visibility: %+v, %v", managerReply, err)
	}
	_, err = svc.Create(e.ctx, y, yStep, api.StepCommentInput{Text: "کنجکاوی", ParentId: &c2.Id})
	wantStatus(t, err, comments.StatusOf, 404, "")
	_, err = svc.Create(e.ctx, y, yStep, api.StepCommentInput{Text: "پاسخ به پاسخ", ParentId: &reply.Id})
	wantStatus(t, err, comments.StatusOf, 400, "")
	if list, _ := svc.List(e.ctx, y, yStep); len(list) != 2 {
		t.Fatalf("y must not see the managers thread: %v", commentTexts(list))
	}
	if list, _ := svc.List(e.ctx, x, xStep); len(list) != 4 {
		t.Fatalf("x list = %v", commentTexts(list))
	}

	// Steps outside my own projects are invisible, even for group members.
	_, err = svc.List(e.ctx, outsider, ownerStep)
	wantStatus(t, err, comments.StatusOf, 404, "")
	_, err = svc.Create(e.ctx, outsider, ownerStep, api.StepCommentInput{Text: "نفوذی"})
	wantStatus(t, err, comments.StatusOf, 404, "")

	// Personal projects keep every comment private to their owner.
	personalProject := e.project(t, outsider, "شخصی")
	personalStep, _ := e.stepOfProject(t, personalProject)
	note, err := svc.Create(e.ctx, outsider, personalStep, api.StepCommentInput{Text: "یادداشت", Visibility: &open})
	if err != nil {
		t.Fatal(err)
	}
	if list, err := svc.List(e.ctx, outsider, personalStep); err != nil || len(list) != 1 || list[0].Id != note.Id {
		t.Fatalf("personal list = %+v, %v", list, err)
	}
	_, err = svc.List(e.ctx, x, personalStep)
	wantStatus(t, err, comments.StatusOf, 404, "")
	if e.notified(t, outsider, api.NotificationKindStepComment) != 0 {
		t.Fatal("private notes must not notify anyone")
	}

	// Per-project counts for the badges.
	count := func(user, project uuid.UUID) (int, int, uuid.UUID) {
		t.Helper()
		list, err := svc.Counts(e.ctx, user, project)
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != 1 {
			t.Fatalf("counts = %+v", list)
		}
		return list[0].Count, list[0].OpenQuestions, list[0].StepId
	}
	if n, q, id := count(y, yProject); n != 2 || q != 0 || id != yStep {
		t.Fatalf("y counts = %d %d %s", n, q, id)
	}
	if n, q, id := count(x, xProject); n != 4 || q != 1 || id != xStep {
		t.Fatalf("x counts = %d %d", n, q)
	}
	if n, q, id := count(owner, ownerProject); n != 4 || q != 1 || id != ownerStep {
		t.Fatalf("owner counts = %d %d", n, q)
	}
	_, err = svc.Counts(e.ctx, y, ownerProject)
	wantStatus(t, err, comments.StatusOf, 404, "")

	// Edit, resolve and delete permissions.
	edited := "ویرایش‌شده"
	updated, err := svc.Update(e.ctx, x, c1.Id, api.StepCommentUpdate{Text: &edited})
	if err != nil || updated.Text != edited || updated.EditedAt == nil || updated.StepId != xStep {
		t.Fatalf("updated = %+v, %v", updated, err)
	}
	_, err = svc.Update(e.ctx, owner, c1.Id, api.StepCommentUpdate{Text: &edited})
	wantStatus(t, err, comments.StatusOf, 403, "forbidden")
	yes := true
	_, err = svc.Update(e.ctx, y, c2.Id, api.StepCommentUpdate{Resolved: &yes})
	wantStatus(t, err, comments.StatusOf, 404, "")
	_, err = svc.Update(e.ctx, y, c1.Id, api.StepCommentUpdate{Resolved: &yes})
	wantStatus(t, err, comments.StatusOf, 400, "not_a_question")
	_, err = svc.Update(e.ctx, y, c1.Id, api.StepCommentUpdate{})
	wantStatus(t, err, comments.StatusOf, 400, "")
	resolved, err := svc.Update(e.ctx, owner, c2.Id, api.StepCommentUpdate{Resolved: &yes})
	if err != nil || !resolved.Resolved || resolved.StepId != ownerStep {
		t.Fatalf("resolved = %+v, %v", resolved, err)
	}
	if _, q, _ := count(x, xProject); q != 0 {
		t.Fatalf("open questions after resolve = %d", q)
	}
	wantStatus(t, svc.Delete(e.ctx, y, c1.Id), comments.StatusOf, 403, "forbidden")
	if err := svc.Delete(e.ctx, owner, c1.Id); err != nil {
		t.Fatal(err)
	}
	if list, _ := svc.List(e.ctx, y, yStep); len(list) != 0 {
		t.Fatalf("deleting a comment must remove its replies too: %v", commentTexts(list))
	}
	wantStatus(t, svc.Delete(e.ctx, owner, c1.Id), comments.StatusOf, 404, "")

	// Notifications: the owner learns about x's comments, x about replies and the resolved question.
	if n := e.notified(t, owner, api.NotificationKindStepComment); n != 2 {
		t.Fatalf("owner step_comment notifications = %d", n)
	}
	if n := e.notified(t, x, api.NotificationKindCommentReply); n != 2 {
		t.Fatalf("x comment_reply notifications = %d", n)
	}
	if n := e.notified(t, x, api.NotificationKindQuestionResolved); n != 1 {
		t.Fatalf("x question_resolved notifications = %d", n)
	}
	if n := e.notified(t, y, api.NotificationKindStepComment); n != 0 {
		t.Fatalf("members must not get step_comment notifications: %d", n)
	}
	var link string
	if err := e.pool.QueryRow(e.ctx, "SELECT link FROM notifications WHERE user_id = $1 AND kind = 'step_comment' ORDER BY created_at LIMIT 1", owner).Scan(&link); err != nil {
		t.Fatal(err)
	}
	if want := "/projects/" + ownerProject.String() + "?step=" + ownerStep.String(); link != want {
		t.Fatalf("owner link = %q, want %q", link, want)
	}
	if err := e.pool.QueryRow(e.ctx, "SELECT link FROM notifications WHERE user_id = $1 AND kind = 'comment_reply' ORDER BY created_at LIMIT 1", x).Scan(&link); err != nil {
		t.Fatal(err)
	}
	if want := "/projects/" + xProject.String() + "?step=" + xStep.String(); link != want {
		t.Fatalf("x link = %q, want %q (the recipient's own copy)", link, want)
	}

	// Leaving the group detaches the copy: group comments are no longer visible there.
	if err := e.svc.RemoveMember(e.ctx, g.Id, x, x); err != nil {
		t.Fatal(err)
	}
	if list, err := svc.List(e.ctx, x, xStep); err != nil || len(list) != 0 {
		t.Fatalf("left member still sees group comments: %v %v", commentTexts(list), err)
	}

	// 20 comments per minute per user; y already wrote one reply above.
	created := 0
	for ; created < 25; created++ {
		if _, err := svc.Create(e.ctx, y, yStep, api.StepCommentInput{Text: "پشت سر هم"}); err != nil {
			wantStatus(t, err, comments.StatusOf, 429, "quota_exceeded")
			break
		}
	}
	if created != 19 {
		t.Fatalf("y wrote %d more comments before the limit, want 19", created)
	}
}

func (e groupEnv) stepOfProject(t *testing.T, project uuid.UUID) (step, plan uuid.UUID) {
	t.Helper()
	if err := e.pool.QueryRow(e.ctx, `SELECT s.id, s.plan_id FROM plan_steps s JOIN plans pl ON pl.id = s.plan_id WHERE pl.project_id = $1`, project).Scan(&step, &plan); err != nil {
		t.Fatal(err)
	}
	return step, plan
}

func TestNotificationsForGroupEvents(t *testing.T) {
	e := newGroupEnv(t)
	owner, a, b, c := e.user(t, "o@example.com"), e.user(t, "a@example.com"), e.user(t, "b@example.com"), e.user(t, "c@example.com")
	private := e.group(t, owner, "Private", api.Private, true)
	public := e.group(t, owner, "Public", api.Public, false)

	req, err := e.svc.RequestToJoinGroup(e.ctx, private.Id, a, api.JoinRequestCreate{})
	if err != nil {
		t.Fatal(err)
	}
	if n := e.notified(t, owner, api.NotificationKindJoinRequest); n != 1 {
		t.Fatalf("join_request = %d", n)
	}
	if n := e.notified(t, a, api.NotificationKindJoinRequest); n != 0 {
		t.Fatal("the requester notified themselves")
	}
	if _, err := e.svc.DecideJoinRequest(e.ctx, private.Id, owner, req.Id, api.JoinRequestStatusApproved); err != nil {
		t.Fatal(err)
	}
	if n := e.notified(t, a, api.NotificationKindJoinApproved); n != 1 {
		t.Fatalf("join_approved = %d", n)
	}
	rejected, err := e.svc.RequestToJoinGroup(e.ctx, private.Id, b, api.JoinRequestCreate{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.DecideJoinRequest(e.ctx, private.Id, owner, rejected.Id, api.JoinRequestStatusRejected); err != nil {
		t.Fatal(err)
	}
	if n := e.notified(t, b, api.NotificationKindJoinRejected); n != 1 {
		t.Fatalf("join_rejected = %d", n)
	}
	e.join(t, public.Id, c)
	if n := e.notified(t, owner, api.NotificationKindGroupJoined); n != 1 {
		t.Fatalf("group_joined = %d", n)
	}
	invite, err := e.svc.CreateInvite(e.ctx, private.Id, owner, api.TeamInviteCreate{Role: api.Member})
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(*invite.Url, "http://localhost:8088/invites/")
	if _, err := e.svc.AcceptInvite(e.ctx, c, token); err != nil {
		t.Fatal(err)
	}
	if n := e.notified(t, owner, api.NotificationKindInviteAccepted); n != 1 {
		t.Fatalf("invite_accepted = %d", n)
	}

	// The owner's inbox: paging, unread-only, mark read.
	svc := notifications.NewService(e.pool)
	two := 2
	page, err := svc.List(e.ctx, owner, api.ListNotificationsParams{Limit: &two})
	if err != nil || len(page.Items) != 2 || page.NextCursor == nil || page.UnreadCount != 4 {
		t.Fatalf("page 1 = %+v, %v", page, err)
	}
	if page.Items[0].Kind != api.NotificationKindInviteAccepted || page.Items[0].Actor == nil || page.Items[0].Actor.UserId != c ||
		page.Items[0].Link == nil || *page.Items[0].Link != "/teams/"+private.Id.String() {
		t.Fatalf("newest notification = %+v", page.Items[0])
	}
	rest, err := svc.List(e.ctx, owner, api.ListNotificationsParams{Limit: &two, Cursor: page.NextCursor})
	if err != nil || len(rest.Items) != 2 || rest.NextCursor != nil || rest.Items[0].Kind != api.NotificationKindJoinRequest {
		t.Fatalf("page 2 = %+v, %v", rest, err)
	}
	raw, _ := json.Marshal(page)
	if strings.Contains(string(raw), "@example.com") {
		t.Fatalf("notifications leak an email: %s", raw)
	}
	bad := "garbage"
	_, err = svc.List(e.ctx, owner, api.ListNotificationsParams{Cursor: &bad})
	wantStatus(t, err, notifications.StatusOf, 400, "invalid_cursor")

	if err := svc.MarkRead(e.ctx, owner, api.NotificationsReadInput{Ids: &[]uuid.UUID{page.Items[0].Id}}); err != nil {
		t.Fatal(err)
	}
	// Other users cannot mark someone else's notifications.
	if err := svc.MarkRead(e.ctx, a, api.NotificationsReadInput{Ids: &[]uuid.UUID{page.Items[1].Id}}); err != nil {
		t.Fatal(err)
	}
	unread := true
	list, err := svc.List(e.ctx, owner, api.ListNotificationsParams{UnreadOnly: &unread})
	if err != nil || len(list.Items) != 3 || list.UnreadCount != 3 {
		t.Fatalf("unread list = %+v, %v", list, err)
	}
	counts, err := svc.Counts(e.ctx, owner)
	if err != nil || counts.Notifications != 3 {
		t.Fatalf("counts = %+v, %v", counts, err)
	}
	all := true
	if err := svc.MarkRead(e.ctx, owner, api.NotificationsReadInput{All: &all}); err != nil {
		t.Fatal(err)
	}
	if counts, _ = svc.Counts(e.ctx, owner); counts.Notifications != 0 {
		t.Fatalf("counts after read all = %+v", counts)
	}
	wantStatus(t, svc.MarkRead(e.ctx, owner, api.NotificationsReadInput{}), notifications.StatusOf, 400, "")
}
