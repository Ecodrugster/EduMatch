export interface Project {
  id: number;
  owner_id: number;
  title: string;
  description?: string;
  skills_required?: string[];
  status?: string; // 'open' | 'completed'
  deadline?: string;
  is_open?: boolean;
  match_score?: number;
  start_date?: string;
  end_date?: string;
  created_at?: string;
  updated_at?: string;
}

export type UserRole = 'student' | 'author' | 'curator' | 'admin';

export interface User {
  id: number;
  username: string;
  email?: string;
  role?: UserRole;
  portfolio_url?: string;
  skills?: string[];
  bio?: string;
  avatar_url?: string;
  avg_peer_score?: number;
  telegram_chat_id?: number;
  telegram_username?: string;
  telegram_notifications_enabled?: boolean;
}

export interface Skill {
  id: number;
  name: string;
  category: string;
}

export interface UserSkill {
  id: number;
  user_id: number;
  skill_id: number;
  skill_name: string;
  category: string;
  level: number;
  evidence_type: string;
  evidence_url?: string;
  verified: boolean;
}

export interface RoleRequirement {
  id?: number;
  role_id?: number;
  skill_id: number;
  skill_name?: string;
  min_level: number;
  weight: number;
}

export interface ProjectRole {
  id: number;
  project_id: number;
  title: string;
  hours_per_week: number;
  requirements?: RoleRequirement[];
  assigned_user?: TeamMember;
}

export interface CandidateParts {
  sSkills: number;
  sTime: number;
  sRel: number;
}

export interface Candidate {
  userId: number;
  username: string;
  email: string;
  avatar_url?: string;
  bio?: string;
  score: number;
  parts: CandidateParts;
  reasons: string[];
  hoursPerWeek: number;
  avgPeerScore?: number;
  skills?: UserSkill[];
  eligible: boolean;
}

export interface TeamMemberCandidate {
  roleId: number;
  roleTitle: string;
  userId: number;
  username: string;
  avatar_url?: string;
  score: number;
  parts: CandidateParts;
  reasons: string[];
}

export interface TeamVariant {
  teamScore: number;
  avgScore: number;
  minScore: number;
  members: TeamMemberCandidate[];
}

export interface TeamMember {
  id: number;
  project_id: number;
  role_id: number;
  role_title?: string;
  user_id: number;
  username?: string;
  email?: string;
  avatar_url?: string;
  joined_at?: string;
}

export interface PeerReview {
  id?: number;
  project_id: number;
  author_id?: number;
  author_name?: string;
  target_id: number;
  target_name?: string;
  contribution: number;
  deadlines: number;
  communication: number;
  quality: number;
  comment?: string;
  created_at?: string;
}

export interface ProjectTrackRecord {
  project_id: number;
  project_title: string;
  role_title: string;
  avg_quality: number;
  avg_overall: number;
  review_count: number;
}

export interface UserProfileDetail {
  user: User;
  hours_per_week: number;
  skills: UserSkill[];
  track_record: ProjectTrackRecord[];
}

export interface Invite {
  id: number;
  role_id: number;
  role_title?: string;
  project_id?: number;
  project_title?: string;
  user_id: number;
  username?: string;
  avatar_url?: string;
  direction: 'invite' | 'apply';
  status: 'pending' | 'accepted' | 'rejected' | 'canceled';
  created_at?: string;
}

export interface ScoreWeights {
  skills: number;
  time: number;
  reliability: number;
}

export interface TelegramStatus {
  linked: boolean;
  bot_configured: boolean;
  bot_username: string;
  telegram_chat_id?: number;
  telegram_username?: string;
  notifications_enabled: boolean;
}

export interface TelegramLinkResponse {
  token: string;
  deep_link: string;
  bot_username: string;
  expires_at: string;
}

export interface TelegramNotificationLog {
  id: number;
  user_id?: number;
  username?: string;
  chat_id: number;
  event_type: string;
  event_key?: string;
  message_text: string;
  reply_markup_json?: string;
  status: 'pending' | 'sent' | 'failed' | 'skipped';
  attempts: number;
  max_attempts: number;
  last_error?: string;
  next_retry_at?: string;
  created_at: string;
  sent_at?: string;
}

export interface TelegramReminderSummary {
  deadline_reminders_sent: number;
  invite_reminders_sent: number;
  retried_count: number;
}

export interface CuratorMemberActivity {
  user_id: number;
  username: string;
  role_title: string;
  tasks_done: number;
  reviews_given: number;
  is_inactive: boolean;
}

export interface CuratorProjectHealth {
  project_id: number;
  title: string;
  status: string;
  deadline?: string;
  is_overdue: boolean;
  total_tasks: number;
  overdue_tasks: number;
  team_size: number;
  members: CuratorMemberActivity[];
  peer_reviews_ok: boolean;
}

export interface CuratorDashboardData {
  total_projects: number;
  active_projects: number;
  overdue_projects: number;
  projects: CuratorProjectHealth[];
}
