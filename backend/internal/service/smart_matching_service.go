package service

import (
	"context"
	"fmt"
	"math"
	"sort"

	"edumatch/config"
	"edumatch/internal/domain"
	"edumatch/internal/repository"
)

const (
	WeightSkills     = 0.6
	WeightTime       = 0.2
	WeightReliabilty = 0.2

	UnverifiedFactor = 0.6
	NewbieReliabilty = 0.6
)

type ScoreWeights struct {
	Skills      float64
	Time        float64
	Reliability float64
}

// InviteEventNotifier decouples matching/invite operations from delivery channels (Telegram, in-app).
type InviteEventNotifier interface {
	OnInviteCreated(ctx context.Context, invite *domain.Invite)
	OnInviteResponded(ctx context.Context, invite *domain.Invite, accepted bool)
}

func DefaultScoreWeights() ScoreWeights {
	def := config.DefaultMatchingConfig()
	return ScoreWeights{
		Skills:      def.WeightSkills,
		Time:        def.WeightTime,
		Reliability: def.WeightReliability,
	}
}

func normalizeWeights(w ScoreWeights, fallback ScoreWeights) ScoreWeights {
	if w.Skills < 0 || w.Time < 0 || w.Reliability < 0 {
		return fallback
	}
	sum := w.Skills + w.Time + w.Reliability
	if sum <= 0 {
		return fallback
	}
	return ScoreWeights{
		Skills:      w.Skills / sum,
		Time:        w.Time / sum,
		Reliability: w.Reliability / sum,
	}
}

type SmartMatchingService struct {
	repo     repository.SmartMatchingRepo
	cfg      config.MatchingConfig
	notifier InviteEventNotifier
}

func NewSmartMatchingService(repo repository.SmartMatchingRepo) *SmartMatchingService {
	return NewSmartMatchingServiceWithConfig(repo, config.DefaultMatchingConfig())
}

func NewSmartMatchingServiceWithConfig(repo repository.SmartMatchingRepo, cfg config.MatchingConfig) *SmartMatchingService {
	return &SmartMatchingService{repo: repo, cfg: cfg}
}

func (s *SmartMatchingService) SetInviteNotifier(n InviteEventNotifier) {
	s.notifier = n
}

func (s *SmartMatchingService) defaultWeights() ScoreWeights {
	return ScoreWeights{
		Skills:      s.cfg.WeightSkills,
		Time:        s.cfg.WeightTime,
		Reliability: s.cfg.WeightReliability,
	}
}

// ScoreCandidate calculates matching score using configured default weights.
func (s *SmartMatchingService) ScoreCandidate(role *domain.ProjectRole, user *domain.User, hoursPerWeek int, userSkills []domain.UserSkill, activeProjects int) domain.Candidate {
	return s.ScoreCandidateWithWeights(role, user, hoursPerWeek, userSkills, activeProjects, s.defaultWeights())
}

// ScoreCandidateWithWeights calculates matching score, parts and detailed explanation reasons with custom weights.
func (s *SmartMatchingService) ScoreCandidateWithWeights(role *domain.ProjectRole, user *domain.User, hoursPerWeek int, userSkills []domain.UserSkill, activeProjects int, weights ScoreWeights) domain.Candidate {
	w := normalizeWeights(weights, s.defaultWeights())
	var reasons []string
	var weighted float64
	var totalWeight float64

	// Skills map for quick lookup
	usMap := make(map[int64]domain.UserSkill)
	for _, us := range userSkills {
		usMap[us.SkillID] = us
	}

	for _, req := range role.Requirements {
		totalWeight += float64(req.Weight)
		us, exists := usMap[req.SkillID]
		if !exists {
			reasons = append(reasons, fmt.Sprintf("− нет навыка %s", req.SkillName))
			continue
		}

		levelFit := math.Min(float64(us.Level)/float64(req.MinLevel), 1.0)
		factor := s.cfg.UnverifiedFactor
		if us.Verified {
			factor = 1.0
		}
		weighted += float64(req.Weight) * levelFit * factor

		if levelFit >= 1.0 && us.Verified {
			reasons = append(reasons, fmt.Sprintf("+ %s %d/5, подтверждён", req.SkillName, us.Level))
		} else if levelFit >= 1.0 {
			reasons = append(reasons, fmt.Sprintf("~ %s %d/5, не подтверждён", req.SkillName, us.Level))
		} else {
			reasons = append(reasons, fmt.Sprintf("− %s: %d из нужных %d", req.SkillName, us.Level, req.MinLevel))
		}
	}

	sSkills := 0.0
	if totalWeight > 0 {
		sSkills = weighted / totalWeight
	}

	roleHours := float64(role.HoursPerWeek)
	if roleHours <= 0 {
		roleHours = 1
	}
	sTime := math.Min(float64(hoursPerWeek)/roleHours, 1.0)
	if sTime < 1.0 {
		reasons = append(reasons, fmt.Sprintf("− готов %d ч/нед из %d", hoursPerWeek, role.HoursPerWeek))
	}

	sRel := s.cfg.NewbieReliability
	if user.AvgPeerScore != nil && *user.AvgPeerScore > 0 {
		sRel = *user.AvgPeerScore / 5.0
		reasons = append(reasons, fmt.Sprintf("+ надёжность %.1f/5", *user.AvgPeerScore))
	} else {
		reasons = append(reasons, "~ пока нет отзывов")
	}

	finalScore := w.Skills*sSkills + w.Time*sTime + w.Reliability*sRel
	roundedScore := int(math.Round(finalScore * 100))
	eligible := roundedScore >= s.cfg.MinScoreCutoff && activeProjects < s.cfg.MaxActiveProjects

	return domain.Candidate{
		UserID:       user.ID,
		Username:     user.Username,
		Email:        user.Email,
		AvatarURL:    user.AvatarURL,
		Bio:          user.Bio,
		Score:        roundedScore,
		Parts:        domain.ScoreParts{SSkills: sSkills, STime: sTime, SRel: sRel},
		Reasons:      reasons,
		HoursPerWeek: hoursPerWeek,
		AvgPeerScore: user.AvgPeerScore,
		Skills:       userSkills,
		Eligible:     eligible,
	}
}

// GetRoleCandidates returns ranked candidates for a specific role using default weights.
func (s *SmartMatchingService) GetRoleCandidates(ctx context.Context, roleID int64) ([]domain.Candidate, error) {
	return s.GetRoleCandidatesWithWeights(ctx, roleID, s.defaultWeights())
}

// GetRoleCandidatesWithWeights returns ranked candidates for a specific role with custom formula weights.
func (s *SmartMatchingService) GetRoleCandidatesWithWeights(ctx context.Context, roleID int64, weights ScoreWeights) ([]domain.Candidate, error) {
	role, err := s.repo.GetRoleByID(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("role not found: %w", err)
	}

	users, availMap, skillsMap, activeProjectsMap, err := s.repo.GetAllCandidateUsers(ctx)
	if err != nil {
		return nil, err
	}

	// Exclude existing members of this project
	members, err := s.repo.GetTeamMembers(ctx, role.ProjectID)
	excludeUsers := make(map[int64]bool)
	if err == nil {
		for _, m := range members {
			excludeUsers[m.UserID] = true
		}
	}

	var candidates []domain.Candidate
	for _, u := range users {
		if excludeUsers[u.ID] {
			continue
		}

		hours := availMap[u.ID]
		if hours <= 0 {
			hours = 20
		}
		uSkills := skillsMap[u.ID]
		activeCount := activeProjectsMap[u.ID]

		cand := s.ScoreCandidateWithWeights(role, u, hours, uSkills, activeCount, weights)
		if cand.Eligible {
			candidates = append(candidates, cand)
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	return candidates, nil
}

// BuildTeamVariants builds up to configured best team combinations using default weights.
func (s *SmartMatchingService) BuildTeamVariants(ctx context.Context, projectID int64, topN int, variantsCount int) ([]domain.TeamVariant, string, error) {
	return s.BuildTeamVariantsWithWeights(ctx, projectID, topN, variantsCount, s.defaultWeights())
}

// BuildTeamVariantsWithWeights builds best team combinations with custom formula weights.
func (s *SmartMatchingService) BuildTeamVariantsWithWeights(ctx context.Context, projectID int64, topN int, variantsCount int, weights ScoreWeights) ([]domain.TeamVariant, string, error) {
	if topN <= 0 {
		topN = s.cfg.TopCandidatesPerRole
	}
	if variantsCount <= 0 {
		variantsCount = s.cfg.TeamVariantsCount
	}

	roles, err := s.repo.GetProjectRoles(ctx, projectID)
	if err != nil {
		return nil, "", err
	}
	if len(roles) == 0 {
		return nil, "В проекте нет настроенных ролей", nil
	}

	type rolePool struct {
		RoleID     int64
		RoleTitle  string
		Candidates []domain.Candidate
	}

	var pools []rolePool
	for _, r := range roles {
		if r.AssignedUser != nil {
			pools = append(pools, rolePool{
				RoleID:    r.ID,
				RoleTitle: r.Title,
				Candidates: []domain.Candidate{
					{
						UserID:    r.AssignedUser.UserID,
						Username:  r.AssignedUser.Username,
						AvatarURL: r.AssignedUser.AvatarURL,
						Score:     100,
						Reasons:   []string{"✓ Уже утверждён в составе команды"},
					},
				},
			})
			continue
		}

		cands, err := s.GetRoleCandidatesWithWeights(ctx, r.ID, weights)
		if err != nil {
			return nil, "", err
		}
		if len(cands) == 0 {
			return nil, fmt.Sprintf("Роль «%s» не закрыта", r.Title), nil
		}

		if len(cands) > topN {
			cands = cands[:topN]
		}

		pools = append(pools, rolePool{
			RoleID:     r.ID,
			RoleTitle:  r.Title,
			Candidates: cands,
		})
	}

	var combinations []domain.TeamVariant
	var walk func(i int, picked []domain.TeamMemberCandidate, used map[int64]bool)

	walk = func(i int, picked []domain.TeamMemberCandidate, used map[int64]bool) {
		if i == len(pools) {
			var sum int
			minScore := 101
			for _, p := range picked {
				sum += p.Score
				if p.Score < minScore {
					minScore = p.Score
				}
			}
			avg := float64(sum) / float64(len(picked))
			teamScore := int(math.Round(s.cfg.TeamAvgWeight*avg + s.cfg.TeamMinWeight*float64(minScore)))

			membersCopy := make([]domain.TeamMemberCandidate, len(picked))
			copy(membersCopy, picked)

			combinations = append(combinations, domain.TeamVariant{
				TeamScore: teamScore,
				AvgScore:  int(math.Round(avg)),
				MinScore:  minScore,
				Members:   membersCopy,
			})
			return
		}

		for _, c := range pools[i].Candidates {
			if used[c.UserID] {
				continue
			}
			used[c.UserID] = true
			picked = append(picked, domain.TeamMemberCandidate{
				RoleID:    pools[i].RoleID,
				RoleTitle: pools[i].RoleTitle,
				UserID:    c.UserID,
				Username:  c.Username,
				AvatarURL: c.AvatarURL,
				Score:     c.Score,
				Parts:     c.Parts,
				Reasons:   c.Reasons,
			})

			walk(i+1, picked, used)

			picked = picked[:len(picked)-1]
			delete(used, c.UserID)
		}
	}

	walk(0, []domain.TeamMemberCandidate{}, make(map[int64]bool))

	if len(combinations) == 0 {
		return nil, "Не удалось сформировать варианты команды без повторяющихся участников", nil
	}

	sort.Slice(combinations, func(i, j int) bool {
		return combinations[i].TeamScore > combinations[j].TeamScore
	})

	if len(combinations) > variantsCount {
		combinations = combinations[:variantsCount]
	}

	return combinations, "", nil
}

func (s *SmartMatchingService) ListSkills(ctx context.Context) ([]domain.Skill, error) {
	return s.repo.ListSkills(ctx)
}

func (s *SmartMatchingService) CreateProjectWithRoles(ctx context.Context, p *domain.Project, roles []domain.RoleInput) (int64, error) {
	return s.repo.CreateProjectWithRoles(ctx, p, roles)
}

func (s *SmartMatchingService) GetProjectRoles(ctx context.Context, projectID int64) ([]domain.ProjectRole, error) {
	return s.repo.GetProjectRoles(ctx, projectID)
}

func (s *SmartMatchingService) CreateInvite(ctx context.Context, inv *domain.Invite) error {
	if err := s.repo.CreateInvite(ctx, inv); err != nil {
		return err
	}
	if s.notifier != nil && inv.Direction == "invite" {
		if full, err := s.repo.GetInviteByID(ctx, inv.ID); err == nil {
			s.notifier.OnInviteCreated(ctx, full)
		}
	}
	return nil
}

func (s *SmartMatchingService) AcceptInvite(ctx context.Context, inviteID int64) error {
	full, _ := s.repo.GetInviteByID(ctx, inviteID)
	if err := s.repo.AcceptInvite(ctx, inviteID); err != nil {
		return err
	}
	if s.notifier != nil && full != nil {
		full.Status = "accepted"
		s.notifier.OnInviteResponded(ctx, full, true)
	}
	return nil
}

func (s *SmartMatchingService) RejectInvite(ctx context.Context, inviteID int64) error {
	full, _ := s.repo.GetInviteByID(ctx, inviteID)
	if err := s.repo.RejectInvite(ctx, inviteID); err != nil {
		return err
	}
	if s.notifier != nil && full != nil {
		full.Status = "rejected"
		s.notifier.OnInviteResponded(ctx, full, false)
	}
	return nil
}

func (s *SmartMatchingService) GetInviteByID(ctx context.Context, inviteID int64) (*domain.Invite, error) {
	return s.repo.GetInviteByID(ctx, inviteID)
}

func (s *SmartMatchingService) ListInvitesByRole(ctx context.Context, roleID int64) ([]domain.Invite, error) {
	return s.repo.ListInvitesByRole(ctx, roleID)
}

func (s *SmartMatchingService) ListInvitesByUser(ctx context.Context, userID int64) ([]domain.Invite, error) {
	return s.repo.ListInvitesByUser(ctx, userID)
}

func (s *SmartMatchingService) GetTeamMembers(ctx context.Context, projectID int64) ([]domain.TeamMember, error) {
	return s.repo.GetTeamMembers(ctx, projectID)
}

func (s *SmartMatchingService) CompleteProject(ctx context.Context, projectID int64) error {
	return s.repo.CompleteProject(ctx, projectID)
}

func (s *SmartMatchingService) CreatePeerReview(ctx context.Context, review *domain.PeerReview) error {
	return s.repo.CreatePeerReview(ctx, review)
}

func (s *SmartMatchingService) ListPeerReviewsByProject(ctx context.Context, projectID int64) ([]domain.PeerReview, error) {
	return s.repo.ListPeerReviewsByProject(ctx, projectID)
}

func (s *SmartMatchingService) GetUserProfileDetail(ctx context.Context, userID int64) (*domain.UserProfileDetail, error) {
	return s.repo.GetUserProfileDetail(ctx, userID)
}

func (s *SmartMatchingService) UpsertUserSkill(ctx context.Context, userID int64, in domain.UserSkillInput) (*domain.UserSkill, error) {
	return s.repo.UpsertUserSkill(ctx, userID, in)
}

func (s *SmartMatchingService) DeleteUserSkill(ctx context.Context, userID, skillID int64) error {
	return s.repo.DeleteUserSkill(ctx, userID, skillID)
}

func (s *SmartMatchingService) UpdateUserAvailabilityAndPortfolio(ctx context.Context, userID int64, hoursPerWeek *int, portfolioURL *string) error {
	return s.repo.UpdateUserAvailabilityAndPortfolio(ctx, userID, hoursPerWeek, portfolioURL)
}

func (s *SmartMatchingService) GetCuratorDashboard(ctx context.Context) (*domain.CuratorDashboardData, error) {
	return s.repo.GetCuratorDashboard(ctx)
}
