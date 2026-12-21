import axiosInstance from './axios';
import {
  Skill,
  ProjectRole,
  Candidate,
  TeamVariant,
  TeamMember,
  PeerReview,
  UserProfileDetail,
  UserSkill,
  Invite,
  ScoreWeights,
  TelegramStatus,
  TelegramLinkResponse,
  TelegramNotificationLog,
  TelegramReminderSummary,
  CuratorDashboardData,
} from '../types';

export const fetchSkills = async (): Promise<Skill[]> => {
  const response = await axiosInstance.get('/api/skills');
  return response.data.skills || [];
};

export const fetchProjectRoles = async (projectId: number): Promise<ProjectRole[]> => {
  const response = await axiosInstance.get(`/api/projects/${projectId}/roles`);
  return response.data.roles || [];
};

export const fetchRoleCandidates = async (roleId: number, weights?: ScoreWeights): Promise<Candidate[]> => {
  const params = weights
    ? { wSkills: weights.skills, wTime: weights.time, wRel: weights.reliability }
    : undefined;
  const response = await axiosInstance.get(`/api/roles/${roleId}/candidates`, { params });
  return response.data.candidates || [];
};

export const fetchTeamVariants = async (
  projectId: number,
  weights?: ScoreWeights
): Promise<{ error: string | null; variants: TeamVariant[] }> => {
  const params = weights
    ? { wSkills: weights.skills, wTime: weights.time, wRel: weights.reliability }
    : undefined;
  const response = await axiosInstance.get(`/api/projects/${projectId}/team-variants`, { params });
  return response.data;
};

export const sendRoleInvite = async (roleId: number, userId: number, direction: 'invite' | 'apply' = 'invite') => {
  const response = await axiosInstance.post(`/api/roles/${roleId}/invites`, {
    user_id: userId,
    direction,
  });
  return response.data;
};

export const fetchRoleInvites = async (roleId: number): Promise<Invite[]> => {
  const response = await axiosInstance.get(`/api/roles/${roleId}/invites`);
  return response.data.invites || [];
};

export const fetchMyInvites = async (): Promise<Invite[]> => {
  const response = await axiosInstance.get('/api/invites/my');
  return response.data.invites || [];
};

export const acceptInvite = async (inviteId: number) => {
  const response = await axiosInstance.post(`/api/invites/${inviteId}/accept`);
  return response.data;
};

export const rejectInvite = async (inviteId: number) => {
  const response = await axiosInstance.post(`/api/invites/${inviteId}/reject`);
  return response.data;
};

export const fetchProjectTeam = async (projectId: number): Promise<TeamMember[]> => {
  const response = await axiosInstance.get(`/api/projects/${projectId}/team`);
  return response.data.members || [];
};

export const completeProject = async (projectId: number) => {
  const response = await axiosInstance.post(`/api/projects/${projectId}/complete`);
  return response.data;
};

export const submitPeerReview = async (
  projectId: number,
  review: {
    target_id: number;
    contribution: number;
    deadlines: number;
    communication: number;
    quality: number;
    comment: string;
  }
) => {
  const response = await axiosInstance.post(`/api/projects/${projectId}/peer-reviews`, review);
  return response.data;
};

export const fetchProjectPeerReviews = async (projectId: number): Promise<PeerReview[]> => {
  const response = await axiosInstance.get(`/api/projects/${projectId}/peer-reviews`);
  return response.data.reviews || [];
};

export const fetchUserProfileDetail = async (userId: number): Promise<UserProfileDetail> => {
  const response = await axiosInstance.get(`/api/users/${userId}/profile`);
  return response.data.profile;
};

export const upsertMySkill = async (input: {
  skill_id: number;
  level: number;
  evidence_type: string;
  evidence_url: string;
}): Promise<UserSkill> => {
  const response = await axiosInstance.post('/api/users/me/skills', input);
  return response.data.skill;
};

export const deleteMySkill = async (skillId: number) => {
  const response = await axiosInstance.delete(`/api/users/me/skills/${skillId}`);
  return response.data;
};

export const updateMyAvailabilityAndPortfolio = async (input: {
  hours_per_week?: number;
  portfolio_url?: string;
}) => {
  const response = await axiosInstance.patch('/api/users/me/availability', input);
  return response.data;
};

export const fetchCuratorDashboard = async (): Promise<CuratorDashboardData> => {
  const response = await axiosInstance.get('/api/curator/dashboard');
  return response.data.dashboard;
};

// ---- Telegram Bot API ----

export const fetchTelegramStatus = async (): Promise<TelegramStatus> => {
  const response = await axiosInstance.get('/api/telegram/status');
  return response.data.status;
};

export const generateTelegramLink = async (): Promise<TelegramLinkResponse> => {
  const response = await axiosInstance.post('/api/telegram/link');
  return response.data;
};

export const unlinkTelegram = async () => {
  const response = await axiosInstance.delete('/api/telegram/unlink');
  return response.data;
};

export const updateTelegramPreferences = async (enabled: boolean) => {
  const response = await axiosInstance.patch('/api/telegram/preferences', { enabled });
  return response.data;
};

export const fetchTelegramLogs = async (all = false): Promise<TelegramNotificationLog[]> => {
  const response = await axiosInstance.get('/api/telegram/logs', { params: all ? { all: 'true' } : undefined });
  return response.data.logs || [];
};

export const retryTelegramLog = async (logId: number): Promise<TelegramNotificationLog> => {
  const response = await axiosInstance.post(`/api/telegram/logs/${logId}/retry`);
  return response.data.log;
};

export const runTelegramReminders = async (): Promise<TelegramReminderSummary> => {
  const response = await axiosInstance.post('/api/telegram/reminders/run');
  return response.data.summary;
};

export const simulateTelegramUpdate = async (payload: {
  command?: string;
  callback_data?: string;
  chat_id?: number;
  username?: string;
}): Promise<{ reply: string; chat_id: number }> => {
  const response = await axiosInstance.post('/api/telegram/simulate', payload);
  return response.data;
};
