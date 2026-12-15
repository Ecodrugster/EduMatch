package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"edumatch/internal/domain"
)

type mockSmartMatchingRepo struct {
	roles          map[int64]*domain.ProjectRole
	projectRoles   map[int64][]domain.ProjectRole
	users          []*domain.User
	availMap       map[int64]int
	skillsMap      map[int64][]domain.UserSkill
	activeProjects map[int64]int
	teamMembers    map[int64][]domain.TeamMember
	invites        map[int64]*domain.Invite
	nextInviteID   int64
}

func newMockSmartMatchingRepo() *mockSmartMatchingRepo {
	return &mockSmartMatchingRepo{
		roles:          make(map[int64]*domain.ProjectRole),
		projectRoles:   make(map[int64][]domain.ProjectRole),
		availMap:       make(map[int64]int),
		skillsMap:      make(map[int64][]domain.UserSkill),
		activeProjects: make(map[int64]int),
		teamMembers:    make(map[int64][]domain.TeamMember),
		invites:        make(map[int64]*domain.Invite),
		nextInviteID:   1,
	}
}

func (m *mockSmartMatchingRepo) ListSkills(ctx context.Context) ([]domain.Skill, error) { return nil, nil }
func (m *mockSmartMatchingRepo) CreateProjectWithRoles(ctx context.Context, p *domain.Project, roles []domain.RoleInput) (int64, error) {
	return 1, nil
}
func (m *mockSmartMatchingRepo) GetProjectRoles(ctx context.Context, projectID int64) ([]domain.ProjectRole, error) {
	return m.projectRoles[projectID], nil
}
func (m *mockSmartMatchingRepo) GetRoleByID(ctx context.Context, roleID int64) (*domain.ProjectRole, error) {
	r, ok := m.roles[roleID]
	if !ok {
		return nil, errors.New("role not found")
	}
	return r, nil
}
func (m *mockSmartMatchingRepo) GetRoleRequirements(ctx context.Context, roleID int64) ([]domain.RoleRequirement, error) {
	if r, ok := m.roles[roleID]; ok {
		return r.Requirements, nil
	}
	return nil, nil
}
func (m *mockSmartMatchingRepo) GetAllCandidateUsers(ctx context.Context) ([]*domain.User, map[int64]int, map[int64][]domain.UserSkill, map[int64]int, error) {
	return m.users, m.availMap, m.skillsMap, m.activeProjects, nil
}
func (m *mockSmartMatchingRepo) CreateInvite(ctx context.Context, inv *domain.Invite) error {
	inv.ID = m.nextInviteID
	m.nextInviteID++
	inv.Status = "pending"
	cp := *inv
	m.invites[inv.ID] = &cp
	return nil
}
func (m *mockSmartMatchingRepo) GetInviteByID(ctx context.Context, id int64) (*domain.Invite, error) {
	inv, ok := m.invites[id]
	if !ok {
		return nil, errors.New("invite not found")
	}
	cp := *inv
	return &cp, nil
}
func (m *mockSmartMatchingRepo) ListInvitesByRole(ctx context.Context, roleID int64) ([]domain.Invite, error) {
	return nil, nil
}
func (m *mockSmartMatchingRepo) ListInvitesByUser(ctx context.Context, userID int64) ([]domain.Invite, error) {
	return nil, nil
}
func (m *mockSmartMatchingRepo) AcceptInvite(ctx context.Context, inviteID int64) error {
	inv, ok := m.invites[inviteID]
	if !ok || inv.Status != "pending" {
		return errors.New("cannot accept invite")
	}
	inv.Status = "accepted"
	return nil
}
func (m *mockSmartMatchingRepo) RejectInvite(ctx context.Context, inviteID int64) error {
	inv, ok := m.invites[inviteID]
	if !ok || inv.Status != "pending" {
		return errors.New("cannot reject invite")
	}
	inv.Status = "rejected"
	return nil
}
func (m *mockSmartMatchingRepo) GetTeamMembers(ctx context.Context, projectID int64) ([]domain.TeamMember, error) {
	return m.teamMembers[projectID], nil
}
func (m *mockSmartMatchingRepo) CompleteProject(ctx context.Context, projectID int64) error { return nil }
func (m *mockSmartMatchingRepo) CreatePeerReview(ctx context.Context, review *domain.PeerReview) error {
	return nil
}
func (m *mockSmartMatchingRepo) ListPeerReviewsByProject(ctx context.Context, projectID int64) ([]domain.PeerReview, error) {
	return nil, nil
}
func (m *mockSmartMatchingRepo) RecalculatePeerReviews(ctx context.Context, projectID int64) error {
	return nil
}
func (m *mockSmartMatchingRepo) GetUserProfileDetail(ctx context.Context, userID int64) (*domain.UserProfileDetail, error) {
	return nil, nil
}
func (m *mockSmartMatchingRepo) UpsertUserSkill(ctx context.Context, userID int64, in domain.UserSkillInput) (*domain.UserSkill, error) {
	return nil, nil
}
func (m *mockSmartMatchingRepo) DeleteUserSkill(ctx context.Context, userID, skillID int64) error {
	return nil
}
func (m *mockSmartMatchingRepo) UpdateUserAvailabilityAndPortfolio(ctx context.Context, userID int64, hoursPerWeek *int, portfolioURL *string) error {
	return nil
}
func (m *mockSmartMatchingRepo) GetCuratorDashboard(ctx context.Context) (*domain.CuratorDashboardData, error) {
	return &domain.CuratorDashboardData{}, nil
}
func (m *mockSmartMatchingRepo) GetProjectOwnerID(ctx context.Context, projectID int64) (int64, error) {
	return 100, nil
}

type spyNotifier struct {
	created   []*domain.Invite
	responded []struct {
		invite   *domain.Invite
		accepted bool
	}
}

func (s *spyNotifier) OnInviteCreated(ctx context.Context, invite *domain.Invite) {
	s.created = append(s.created, invite)
}
func (s *spyNotifier) OnInviteResponded(ctx context.Context, invite *domain.Invite, accepted bool) {
	s.responded = append(s.responded, struct {
		invite   *domain.Invite
		accepted bool
	}{invite: invite, accepted: accepted})
}

func TestScoreCandidate_VerifiedBeatsUnverified(t *testing.T) {
	svc := NewSmartMatchingService(newMockSmartMatchingRepo())
	role := &domain.ProjectRole{
		ID: 1, Title: "Frontend", HoursPerWeek: 20,
		Requirements: []domain.RoleRequirement{
			{SkillID: 1, SkillName: "React", MinLevel: 4, Weight: 3},
			{SkillID: 2, SkillName: "TypeScript", MinLevel: 3, Weight: 2},
		},
	}
	user := &domain.User{ID: 1, Username: "alice"}
	verifiedSkills := []domain.UserSkill{
		{SkillID: 1, Level: 5, Verified: true},
		{SkillID: 2, Level: 4, Verified: true},
	}
	unverifiedSkills := []domain.UserSkill{
		{SkillID: 1, Level: 5, Verified: false},
		{SkillID: 2, Level: 4, Verified: false},
	}

	ver := svc.ScoreCandidate(role, user, 20, verifiedSkills, 0)
	unv := svc.ScoreCandidate(role, user, 20, unverifiedSkills, 0)

	if ver.Score <= unv.Score {
		t.Fatalf("expected verified score (%d) > unverified score (%d)", ver.Score, unv.Score)
	}
	if len(ver.Reasons) == 0 || !strings.HasPrefix(ver.Reasons[0], "+") {
		t.Fatalf("expected positive explanation reason, got %v", ver.Reasons)
	}
}

func TestScoreCandidate_CutoffAndCustomWeights(t *testing.T) {
	svc := NewSmartMatchingService(newMockSmartMatchingRepo())
	role := &domain.ProjectRole{
		ID: 1, Title: "Backend", HoursPerWeek: 20,
		Requirements: []domain.RoleRequirement{
			{SkillID: 8, SkillName: "Go", MinLevel: 4, Weight: 3},
		},
	}

	// Candidate in 2 active projects must be filtered out
	busyUser := &domain.User{ID: 2, Username: "busy"}
	busyRes := svc.ScoreCandidate(role, busyUser, 20, []domain.UserSkill{{SkillID: 8, Level: 5, Verified: true}}, 2)
	if busyRes.Eligible {
		t.Fatalf("expected candidate with 2 active projects to be ineligible")
	}

	// Weak candidate (< 40) must be filtered out
	weakUser := &domain.User{ID: 3, Username: "weak"}
	weakRes := svc.ScoreCandidate(role, weakUser, 5, nil, 0)
	if weakRes.Eligible || weakRes.Score >= 40 {
		t.Fatalf("expected weak candidate score < 40 and ineligible, got score=%d eligible=%v", weakRes.Score, weakRes.Eligible)
	}

	// Custom deadline weights favor candidate with full availability over busy expert
	expertBusy := svc.ScoreCandidateWithWeights(
		role, &domain.User{ID: 4, Username: "expert"}, 10,
		[]domain.UserSkill{{SkillID: 8, Level: 5, Verified: true}}, 0,
		ScoreWeights{Skills: 0.2, Time: 0.6, Reliability: 0.2},
	)
	midFree := svc.ScoreCandidateWithWeights(
		role, &domain.User{ID: 5, Username: "free"}, 20,
		[]domain.UserSkill{{SkillID: 8, Level: 3, Verified: true}}, 0,
		ScoreWeights{Skills: 0.2, Time: 0.6, Reliability: 0.2},
	)
	if midFree.Score <= expertBusy.Score {
		t.Fatalf("expected free mid (%d) > busy expert (%d) under deadline weights", midFree.Score, expertBusy.Score)
	}
}

func TestBuildTeamVariants_NoDuplicatesAndUnclosedRole(t *testing.T) {
	repo := newMockSmartMatchingRepo()
	role1 := &domain.ProjectRole{
		ID: 1, ProjectID: 10, Title: "Frontend", HoursPerWeek: 20,
		Requirements: []domain.RoleRequirement{{SkillID: 1, SkillName: "React", MinLevel: 4, Weight: 3}},
	}
	role2 := &domain.ProjectRole{
		ID: 2, ProjectID: 10, Title: "Backend", HoursPerWeek: 20,
		Requirements: []domain.RoleRequirement{{SkillID: 8, SkillName: "Go", MinLevel: 4, Weight: 3}},
	}
	repo.roles[1] = role1
	repo.roles[2] = role2
	repo.projectRoles[10] = []domain.ProjectRole{*role1, *role2}

	score5 := 5.0
	repo.users = []*domain.User{
		{ID: 1, Username: "fullstack_star", AvgPeerScore: &score5},
		{ID: 2, Username: "fe_dev", AvgPeerScore: &score5},
		{ID: 3, Username: "be_dev", AvgPeerScore: &score5},
	}
	repo.availMap = map[int64]int{1: 25, 2: 20, 3: 20}
	repo.skillsMap = map[int64][]domain.UserSkill{
		1: {{SkillID: 1, Level: 5, Verified: true}, {SkillID: 8, Level: 5, Verified: true}},
		2: {{SkillID: 1, Level: 4, Verified: true}},
		3: {{SkillID: 8, Level: 4, Verified: true}},
	}

	svc := NewSmartMatchingService(repo)
	variants, msg, err := svc.BuildTeamVariants(context.Background(), 10, 4, 3)
	if err != nil || msg != "" {
		t.Fatalf("unexpected error/msg: err=%v msg=%s", err, msg)
	}
	if len(variants) == 0 {
		t.Fatalf("expected team variants, got 0")
	}
	for _, v := range variants {
		seen := make(map[int64]bool)
		for _, m := range v.Members {
			if seen[m.UserID] {
				t.Fatalf("duplicate student %d in variant", m.UserID)
			}
			seen[m.UserID] = true
		}
	}

	// Test unclosed role handling
	role3 := &domain.ProjectRole{
		ID: 3, ProjectID: 20, Title: "Blockchain Architect", HoursPerWeek: 30,
		Requirements: []domain.RoleRequirement{{SkillID: 99, SkillName: "Solidity", MinLevel: 5, Weight: 3}},
	}
	repo.roles[3] = role3
	repo.projectRoles[20] = []domain.ProjectRole{*role3}
	repo.users = []*domain.User{{ID: 9, Username: "no_skills"}}
	repo.availMap[9] = 5

	variants2, msg2, err := svc.BuildTeamVariants(context.Background(), 20, 4, 3)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(variants2) != 0 || !strings.Contains(msg2, "Blockchain Architect") || !strings.Contains(msg2, "не закрыта") {
		t.Fatalf("expected unclosed role message, got variants=%d msg=%q", len(variants2), msg2)
	}
}

func TestInviteLifecycle_TriggersNotifier(t *testing.T) {
	repo := newMockSmartMatchingRepo()
	svc := NewSmartMatchingService(repo)
	spy := &spyNotifier{}
	svc.SetInviteNotifier(spy)

	ctx := context.Background()
	inv := &domain.Invite{RoleID: 1, ProjectID: 10, ProjectTitle: "EduMatch", RoleTitle: "Frontend", UserID: 2, Username: "ivan", Direction: "invite"}
	if err := svc.CreateInvite(ctx, inv); err != nil {
		t.Fatalf("CreateInvite failed: %v", err)
	}
	if len(spy.created) != 1 {
		t.Fatalf("expected OnInviteCreated to fire once, got %d", len(spy.created))
	}

	if err := svc.AcceptInvite(ctx, inv.ID); err != nil {
		t.Fatalf("AcceptInvite failed: %v", err)
	}
	if len(spy.responded) != 1 || !spy.responded[0].accepted {
		t.Fatalf("expected OnInviteResponded(accepted=true), got %+v", spy.responded)
	}
}
