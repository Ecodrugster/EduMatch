import React, { useEffect, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { fetchProfile, updateProfile, uploadAvatar, UserProfile } from '../api/profile';
import { fetchMyProjects } from '../api/projects';
import {
  fetchUserProfileDetail,
  fetchMyInvites,
  acceptInvite,
  rejectInvite,
  fetchSkills,
  upsertMySkill,
  deleteMySkill,
  updateMyAvailabilityAndPortfolio,
} from '../api/smartMatching';
import { useAuth } from '../context/AuthContext';
import { Project, UserProfileDetail, Invite, Skill } from '../types';
import { useToast } from '../components/ToastProvider';
import { TelegramBotCard } from '../components/TelegramBotCard';
import { User, Briefcase, Users, CheckCircle, ShieldCheck, Clock, Award, Mail, Plus, Trash2, ExternalLink } from 'lucide-react';

const ROLE_LABELS: Record<string, string> = {
  student: 'Студент',
  author: 'Автор проекта',
  curator: 'Куратор',
  admin: 'Администратор',
};

export default function ProfilePage() {
  const { addToast } = useToast();
  const queryClient = useQueryClient();
  const { userId, userRole } = useAuth();
  const [bio, setBio] = useState('');
  const [skills, setSkills] = useState('');
  const [portfolioUrl, setPortfolioUrl] = useState('');
  const [hoursPerWeek, setHoursPerWeek] = useState<number>(20);
  const [avatarPreview, setAvatarPreview] = useState<string | null>(null);

  // Add/update structured skill form
  const [newSkillId, setNewSkillId] = useState<number>(1);
  const [newSkillLevel, setNewSkillLevel] = useState<number>(3);
  const [newEvidenceType, setNewEvidenceType] = useState<string>('none');
  const [newEvidenceUrl, setNewEvidenceUrl] = useState<string>('');

  const { data: profile, isLoading, isError, error } = useQuery<UserProfile, Error>({
    queryKey: ['profile'],
    queryFn: fetchProfile,
  });

  const { data: detailProfile } = useQuery<UserProfileDetail>({
    queryKey: ['userProfileDetail', userId],
    queryFn: () => fetchUserProfileDetail(userId!),
    enabled: Boolean(userId),
  });

  const { data: catalogSkills = [] } = useQuery<Skill[]>({
    queryKey: ['availableSkills'],
    queryFn: fetchSkills,
  });

  const { data: projects } = useQuery<Project[], Error>({
    queryKey: ['my-projects'],
    queryFn: fetchMyProjects,
  });

  const { data: myInvites = [] } = useQuery<Invite[]>({
    queryKey: ['myInvites', userId],
    queryFn: fetchMyInvites,
    enabled: Boolean(userId),
  });

  useEffect(() => {
    if (profile) {
      setBio(profile.bio || '');
      setSkills(profile.skills ? profile.skills.join(', ') : '');
      if (profile.avatar_url) {
        setAvatarPreview(`/api${profile.avatar_url}`);
      }
    }
  }, [profile]);

  useEffect(() => {
    if (detailProfile) {
      setHoursPerWeek(detailProfile.hours_per_week || 20);
      setPortfolioUrl(detailProfile.user?.portfolio_url || '');
    }
  }, [detailProfile]);

  useEffect(() => {
    if (catalogSkills.length > 0 && !catalogSkills.some(s => s.id === newSkillId)) {
      setNewSkillId(catalogSkills[0].id);
    }
  }, [catalogSkills, newSkillId]);

  useEffect(() => {
    if (isError && error) {
      addToast(error.message || 'Ошибка загрузки профиля', 'error');
    }
  }, [isError, error, addToast]);

  const acceptInviteMutation = useMutation({
    mutationFn: acceptInvite,
    onSuccess: () => {
      addToast('Приглашение принято! Вы добавлены в команду проекта.', 'success');
      queryClient.invalidateQueries({ queryKey: ['myInvites', userId] });
      queryClient.invalidateQueries({ queryKey: ['my-projects'] });
      queryClient.invalidateQueries({ queryKey: ['projectRoles'] });
      queryClient.invalidateQueries({ queryKey: ['projectTeam'] });
      queryClient.invalidateQueries({ queryKey: ['telegramLogs'] });
    },
    onError: (err: any) => {
      addToast(err.response?.data?.error || err.message || 'Ошибка принятия приглашения', 'error');
    },
  });

  const rejectInviteMutation = useMutation({
    mutationFn: rejectInvite,
    onSuccess: () => {
      addToast('Приглашение отклонено. Автор проекта уведомлён.', 'success');
      queryClient.invalidateQueries({ queryKey: ['myInvites', userId] });
      queryClient.invalidateQueries({ queryKey: ['telegramLogs'] });
    },
    onError: (err: any) => {
      addToast(err.response?.data?.error || err.message || 'Ошибка отклонения приглашения', 'error');
    },
  });

  const upsertSkillMutation = useMutation({
    mutationFn: upsertMySkill,
    onSuccess: () => {
      addToast('Навык сохранён в профиле!', 'success');
      setNewEvidenceUrl('');
      queryClient.invalidateQueries({ queryKey: ['userProfileDetail', userId] });
      queryClient.invalidateQueries({ queryKey: ['profile'] });
    },
    onError: (err: any) => {
      addToast(err.response?.data?.error || 'Ошибка сохранения навыка', 'error');
    },
  });

  const deleteSkillMutation = useMutation({
    mutationFn: deleteMySkill,
    onSuccess: () => {
      addToast('Навык удалён', 'success');
      queryClient.invalidateQueries({ queryKey: ['userProfileDetail', userId] });
    },
  });

  const updateMutation = useMutation({
    mutationFn: async () => {
      const skillsArray = skills
        .split(',')
        .map(s => s.trim())
        .filter(s => s.length > 0);
      await updateMyAvailabilityAndPortfolio({
        hours_per_week: hoursPerWeek,
        portfolio_url: portfolioUrl.trim(),
      });
      return updateProfile({ bio, skills: skillsArray });
    },
    onSuccess: updatedProfile => {
      queryClient.setQueryData(['profile'], updatedProfile);
      addToast('Профиль, часы и портфолио успешно обновлены', 'success');
      queryClient.invalidateQueries({ queryKey: ['userProfileDetail', userId] });
    },
    onError: (err: any) => {
      addToast(err.response?.data?.error || err.message || 'Ошибка обновления', 'error');
    },
  });

  const avatarMutation = useMutation({
    mutationFn: uploadAvatar,
    onSuccess: data => {
      setAvatarPreview(`/api${data.avatar_url}`);
      addToast('Фото успешно обновлено', 'success');
      queryClient.invalidateQueries({ queryKey: ['profile'] });
    },
    onError: (err: Error) => {
      addToast(err.message || 'Ошибка загрузки фото', 'error');
    },
  });

  const handleAvatarChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files && e.target.files[0]) {
      const file = e.target.files[0];
      setAvatarPreview(URL.createObjectURL(file));
      avatarMutation.mutate(file);
    }
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    updateMutation.mutate();
  };

  const handleAddSkill = (e: React.FormEvent) => {
    e.preventDefault();
    upsertSkillMutation.mutate({
      skill_id: newSkillId,
      level: newSkillLevel,
      evidence_type: newEvidenceType,
      evidence_url: newEvidenceUrl.trim(),
    });
  };

  if (isLoading) return <div className="text-cyan-800 dark:text-cyan-100 text-center mt-8">Загрузка профиля...</div>;

  const verifiedSkills = detailProfile?.skills?.filter(s => s.verified) || [];
  const otherSkills = detailProfile?.skills?.filter(s => !s.verified) || [];
  const trackRecord = detailProfile?.track_record || [];
  const pendingInvites = myInvites.filter(i => i.status === 'pending');
  const displayRole = detailProfile?.user?.role || userRole || 'student';

  return (
    <div className="p-4 sm:p-8 bg-[radial-gradient(ellipse_at_top_right,_var(--tw-gradient-stops))] from-cyan-50/20 via-slate-50 to-slate-100 dark:from-slate-950 dark:via-slate-900 dark:to-slate-950 transition-colors duration-300 min-h-screen">
      <div className="max-w-3xl mx-auto flex flex-col gap-6">
        {/* Main profile card */}
        <div className="bg-white/80 dark:bg-slate-900/40 p-5 sm:p-8 rounded-2xl border border-slate-200/50 dark:border-slate-800/80 shadow-2xl backdrop-blur-xl">
          <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-6 pb-6 border-b border-gray-100 dark:border-gray-800">
            <div className="flex items-center gap-4 sm:gap-6">
              <div className="relative group cursor-pointer shrink-0">
                <div className="w-20 h-20 sm:w-24 sm:h-24 rounded-full overflow-hidden border-2 border-cyan-400 bg-slate-100 dark:bg-slate-800 flex-shrink-0 shadow-md">
                  {avatarPreview ? (
                    <img src={avatarPreview} alt="Avatar" className="w-full h-full object-cover" />
                  ) : (
                    <div className="w-full h-full flex items-center justify-center">
                      <User size={36} className="text-slate-400 dark:text-slate-500" />
                    </div>
                  )}
                </div>
                <div className="absolute inset-0 bg-black/60 flex items-center justify-center rounded-full opacity-0 group-hover:opacity-100 transition-opacity duration-300">
                  <span className="text-white text-[10px] font-bold text-center px-2">Сменить фото</span>
                </div>
                <input
                  type="file"
                  accept="image/*"
                  className="absolute inset-0 w-full h-full opacity-0 cursor-pointer"
                  onChange={handleAvatarChange}
                  disabled={avatarMutation.isPending}
                />
              </div>

              <div className="flex flex-col gap-1">
                <div className="flex flex-wrap items-center gap-2">
                  <h1 className="text-xl sm:text-2xl font-black text-slate-800 dark:text-slate-100 m-0 tracking-tight">
                    {profile?.username}
                  </h1>
                  <span className="text-[10px] font-bold uppercase px-2 py-0.5 rounded-full bg-cyan-500/10 text-cyan-700 dark:text-cyan-300 border border-cyan-500/20">
                    {ROLE_LABELS[displayRole] || displayRole}
                  </span>
                </div>
                <p className="text-slate-500 dark:text-slate-400 text-xs m-0">{profile?.email}</p>
                {detailProfile?.user?.portfolio_url && (
                  <a
                    href={detailProfile.user.portfolio_url}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex items-center gap-1 text-xs font-semibold text-cyan-600 dark:text-cyan-400 hover:underline mt-0.5"
                  >
                    <ExternalLink size={12} /> Портфолио / GitHub
                  </a>
                )}
                {bio && <p className="text-xs text-slate-600 dark:text-slate-300 mt-1.5 m-0 italic">"{bio}"</p>}
              </div>
            </div>

            {/* Quick Stats: Reliability & Hours */}
            <div className="flex flex-wrap sm:flex-col gap-2 shrink-0 w-full sm:w-auto">
              <div className="flex-1 sm:flex-initial bg-purple-50 dark:bg-purple-950/40 border border-purple-200 dark:border-purple-800 px-3.5 py-2 rounded-xl flex items-center gap-2">
                <Award size={18} className="text-purple-600 dark:text-purple-400 shrink-0" />
                <div>
                  <p className="text-[10px] uppercase font-bold text-purple-700 dark:text-purple-300 m-0">Надёжность</p>
                  <p className="text-sm font-extrabold text-purple-900 dark:text-purple-100 m-0">
                    {detailProfile?.user?.avg_peer_score
                      ? `${detailProfile.user.avg_peer_score.toFixed(1)} / 5.0`
                      : '0.6 (Новичок)'}
                  </p>
                </div>
              </div>

              <div className="flex-1 sm:flex-initial bg-cyan-50 dark:bg-cyan-950/40 border border-cyan-200 dark:border-cyan-800 px-3.5 py-2 rounded-xl flex items-center gap-2">
                <Clock size={18} className="text-cyan-600 dark:text-cyan-400 shrink-0" />
                <div>
                  <p className="text-[10px] uppercase font-bold text-cyan-700 dark:text-cyan-300 m-0">Доступность</p>
                  <p className="text-sm font-extrabold text-cyan-900 dark:text-cyan-100 m-0">
                    {detailProfile?.hours_per_week || 20} ч / нед
                  </p>
                </div>
              </div>
            </div>
          </div>

          {/* Project numbers summary */}
          {projects && (
            <div className="grid grid-cols-2 gap-4 my-6 p-4 bg-slate-50 dark:bg-slate-950/30 rounded-2xl border border-slate-200/50 dark:border-slate-850/80">
              <div className="flex flex-col items-center justify-center p-3 text-center bg-cyan-500/5 rounded-xl border border-cyan-500/10">
                <Briefcase size={18} className="text-cyan-600 dark:text-cyan-400 mb-1" />
                <span className="text-xl font-black text-cyan-600 dark:text-cyan-400">
                  {projects.filter(p => p.owner_id === userId).length}
                </span>
                <span className="text-[10px] text-slate-500 dark:text-slate-400 font-bold uppercase tracking-wider mt-0.5">
                  Созданные проекты
                </span>
              </div>
              <div className="flex flex-col items-center justify-center p-3 text-center bg-emerald-500/5 rounded-xl border border-emerald-500/10">
                <Users size={18} className="text-emerald-600 dark:text-emerald-400 mb-1" />
                <span className="text-xl font-black text-emerald-600 dark:text-emerald-400">
                  {projects.filter(p => p.owner_id !== userId).length}
                </span>
                <span className="text-[10px] text-slate-500 dark:text-slate-400 font-bold uppercase tracking-wider mt-0.5">
                  Участие в командах
                </span>
              </div>
            </div>
          )}

          {/* Incoming Invites Section */}
          {myInvites.length > 0 && (
            <div className="my-6 pt-4 border-t border-gray-100 dark:border-gray-800">
              <div className="flex items-center gap-2 mb-3">
                <Mail size={18} className="text-cyan-500" />
                <h3 className="text-base font-bold text-gray-900 dark:text-white m-0">
                  Приглашения и отклики на роли ({pendingInvites.length} активных)
                </h3>
              </div>
              <div className="flex flex-col gap-2.5">
                {myInvites.map(inv => (
                  <div
                    key={inv.id}
                    className="p-3.5 rounded-xl border border-cyan-200/70 dark:border-cyan-800/60 bg-cyan-50/40 dark:bg-cyan-950/20 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
                  >
                    <div>
                      <h4 className="text-sm font-bold text-gray-900 dark:text-white m-0">
                        {inv.project_title || `Проект #${inv.project_id}`}
                      </h4>
                      <p className="text-xs text-cyan-700 dark:text-cyan-400 font-semibold m-0">
                        Роль: {inv.role_title || `Роль #${inv.role_id}`} •{' '}
                        {inv.direction === 'invite' ? 'Приглашение от автора' : 'Ваш отклик'}
                      </p>
                    </div>
                    <div className="flex flex-wrap items-center gap-2 shrink-0">
                      {inv.status === 'pending' ? (
                        <>
                          <button
                            onClick={() => acceptInviteMutation.mutate(inv.id)}
                            disabled={acceptInviteMutation.isPending || rejectInviteMutation.isPending}
                            className="px-3.5 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold transition-colors cursor-pointer disabled:opacity-50"
                          >
                            Принять
                          </button>
                          <button
                            onClick={() => rejectInviteMutation.mutate(inv.id)}
                            disabled={acceptInviteMutation.isPending || rejectInviteMutation.isPending}
                            className="px-3.5 py-2 rounded-lg bg-rose-50 dark:bg-rose-950/40 border border-rose-200 dark:border-rose-800 text-rose-600 dark:text-rose-300 hover:bg-rose-100 text-xs font-bold transition-colors cursor-pointer disabled:opacity-50"
                          >
                            Отказаться
                          </button>
                        </>
                      ) : (
                        <span
                          className={`px-2.5 py-1 rounded-lg text-xs font-bold ${
                            inv.status === 'accepted'
                              ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950/50 dark:text-emerald-300'
                              : 'bg-gray-100 text-gray-500 dark:bg-gray-800 dark:text-gray-400'
                          }`}
                        >
                          {inv.status === 'accepted'
                            ? '✓ Принято'
                            : inv.status === 'canceled'
                            ? 'Закрыто (роль занята)'
                            : 'Отклонено'}
                        </span>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Telegram Bot Integration Card (prominent near top of profile) */}
          <TelegramBotCard pendingInvites={pendingInvites} />

          {/* Verified Skills Section */}
          <div className="my-6">
            <div className="flex items-center gap-2 mb-3">
              <ShieldCheck size={20} className="text-emerald-500" />
              <h3 className="text-base font-bold text-gray-900 dark:text-white m-0">
                Подтверждённые навыки (Verified Skills)
              </h3>
            </div>

            {verifiedSkills.length === 0 ? (
              <p className="text-xs text-gray-400 italic">
                Пока нет подтверждённых навыков. Добавьте ссылку на GitHub/портфолио ниже или получите оценку качества &ge; 4.0 в Peer Review.
              </p>
            ) : (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                {verifiedSkills.map(s => (
                  <div
                    key={s.id}
                    className="p-3 rounded-xl border border-emerald-200 dark:border-emerald-800/60 bg-emerald-50/60 dark:bg-emerald-950/20 flex flex-col gap-1.5"
                  >
                    <div className="flex justify-between items-center gap-2">
                      <span className="text-xs font-bold text-emerald-950 dark:text-emerald-200 flex items-center gap-1.5">
                        <CheckCircle size={14} className="text-emerald-600 shrink-0" />
                        {s.skill_name}
                      </span>
                      <div className="flex items-center gap-2">
                        <span className="text-xs font-extrabold text-emerald-700 dark:text-emerald-300">
                          Уровень {s.level}/5
                        </span>
                        <button
                          type="button"
                          onClick={() => deleteSkillMutation.mutate(s.skill_id)}
                          className="text-emerald-700/60 hover:text-rose-500 bg-transparent border-none p-0 cursor-pointer"
                          title="Удалить навык"
                        >
                          <Trash2 size={12} />
                        </button>
                      </div>
                    </div>

                    <div className="w-full bg-emerald-200 dark:bg-emerald-900/60 h-1.5 rounded-full overflow-hidden">
                      <div
                        className="bg-emerald-500 h-full rounded-full"
                        style={{ width: `${(s.level / 5) * 100}%` }}
                      ></div>
                    </div>

                    <div className="flex items-center justify-between text-[10px] text-emerald-800 dark:text-emerald-400">
                      <span>{s.category}</span>
                      <span className="font-semibold bg-emerald-100 dark:bg-emerald-900/60 px-1.5 py-0.5 rounded">
                        {s.evidence_type === 'peer_review'
                          ? '✓ Peer Review'
                          : s.evidence_type === 'github'
                          ? '✓ GitHub'
                          : s.evidence_type === 'certificate'
                          ? '✓ Сертификат'
                          : s.evidence_type === 'portfolio'
                          ? '✓ Портфолио'
                          : '✓ Подтверждён'}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>

          {/* Other Skills Section */}
          {otherSkills.length > 0 && (
            <div className="my-6">
              <h4 className="text-xs font-bold text-gray-500 uppercase tracking-wider mb-2">
                Заявленные навыки (не подтверждены):
              </h4>
              <div className="flex flex-wrap gap-2">
                {otherSkills.map(s => (
                  <span
                    key={s.id}
                    className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-medium border border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-800 text-gray-700 dark:text-gray-300"
                  >
                    {s.skill_name} ({s.level}/5)
                    <button
                      type="button"
                      onClick={() => deleteSkillMutation.mutate(s.skill_id)}
                      className="text-gray-400 hover:text-rose-500 bg-transparent border-none p-0 cursor-pointer"
                      title="Удалить"
                    >
                      <Trash2 size={11} />
                    </button>
                  </span>
                ))}
              </div>
            </div>
          )}

          {/* Add / Update Structured Skill Form */}
          {catalogSkills.length > 0 && (
            <form
              onSubmit={handleAddSkill}
              className="my-6 p-4 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/30 flex flex-col gap-3"
            >
              <h4 className="text-xs font-bold text-slate-700 dark:text-slate-200 uppercase tracking-wider m-0">
                Добавить или обновить навык с уровнем (1–5)
              </h4>
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
                <select
                  value={newSkillId}
                  onChange={e => setNewSkillId(Number(e.target.value))}
                  className="p-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white"
                >
                  {catalogSkills.map(sk => (
                    <option key={sk.id} value={sk.id}>
                      {sk.name} ({sk.category})
                    </option>
                  ))}
                </select>
                <select
                  value={newSkillLevel}
                  onChange={e => setNewSkillLevel(Number(e.target.value))}
                  className="p-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white"
                >
                  {[1, 2, 3, 4, 5].map(lvl => (
                    <option key={lvl} value={lvl}>
                      Уровень {lvl} / 5
                    </option>
                  ))}
                </select>
                <select
                  value={newEvidenceType}
                  onChange={e => setNewEvidenceType(e.target.value)}
                  className="p-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white"
                >
                  <option value="none">Без подтверждения</option>
                  <option value="github">GitHub репозиторий</option>
                  <option value="portfolio">Портфолио</option>
                  <option value="certificate">Сертификат</option>
                </select>
              </div>
              <div className="flex flex-col sm:flex-row gap-2">
                <input
                  type="url"
                  value={newEvidenceUrl}
                  onChange={e => setNewEvidenceUrl(e.target.value)}
                  placeholder="Ссылка-подтверждение (https://github.com/... для автоматической верификации)"
                  className="flex-1 p-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-900 text-xs text-slate-900 dark:text-white"
                />
                <button
                  type="submit"
                  disabled={upsertSkillMutation.isPending}
                  className="inline-flex items-center justify-center gap-1.5 px-4 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white text-xs font-bold cursor-pointer disabled:opacity-50"
                >
                  <Plus size={14} /> Сохранить навык
                </button>
              </div>
            </form>
          )}

          {/* Project Track Record Section */}
          <div className="my-6 pt-6 border-t border-gray-100 dark:border-gray-800">
            <h3 className="text-base font-bold text-gray-900 dark:text-white m-0 mb-3">
              Трек-рекорд завершённых проектов
            </h3>

            {trackRecord.length === 0 ? (
              <p className="text-xs text-gray-400 italic">
                Пока нет завершённых проектов с оценками peer review.
              </p>
            ) : (
              <div className="flex flex-col gap-2.5">
                {trackRecord.map((tr, idx) => (
                  <div
                    key={idx}
                    className="p-3.5 rounded-xl border border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-900/40 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
                  >
                    <div>
                      <h4 className="text-sm font-bold text-gray-900 dark:text-white m-0">{tr.project_title}</h4>
                      <p className="text-xs text-cyan-600 dark:text-cyan-400 font-semibold m-0">
                        Роль: {tr.role_title}
                      </p>
                    </div>

                    <div className="sm:text-right">
                      <span className="text-xs font-bold text-purple-700 dark:text-purple-300 bg-purple-50 dark:bg-purple-950/40 border border-purple-200 dark:border-purple-800 px-2 py-1 rounded-lg">
                        Качество: {tr.avg_quality.toFixed(1)} / 5.0
                      </span>
                      <p className="text-[10px] text-gray-400 mt-1 m-0">Отзывов: {tr.review_count}</p>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>

          {/* Edit bio, portfolio & availability form */}
          <form onSubmit={handleSubmit} className="flex flex-col gap-4 pt-6 border-t border-gray-100 dark:border-gray-800">
            <h4 className="text-sm font-bold text-gray-900 dark:text-white m-0">Редактировать данные профиля</h4>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <label className="flex flex-col text-slate-700 dark:text-slate-300 text-xs font-bold gap-1.5">
                Ссылка на портфолио / GitHub
                <input
                  type="url"
                  value={portfolioUrl}
                  onChange={e => setPortfolioUrl(e.target.value)}
                  placeholder="https://github.com/username"
                  className="p-2.5 border border-slate-200 dark:border-slate-800 rounded-xl bg-slate-50/50 dark:bg-slate-950/20 text-slate-900 dark:text-white focus:outline-none focus:border-cyan-500 text-xs font-medium"
                />
              </label>

              <label className="flex flex-col text-slate-700 dark:text-slate-300 text-xs font-bold gap-1.5">
                Доступность (часов в неделю)
                <input
                  type="number"
                  min={1}
                  max={168}
                  value={hoursPerWeek}
                  onChange={e => setHoursPerWeek(Number(e.target.value))}
                  className="p-2.5 border border-slate-200 dark:border-slate-800 rounded-xl bg-slate-50/50 dark:bg-slate-950/20 text-slate-900 dark:text-white focus:outline-none focus:border-cyan-500 text-xs font-medium"
                />
              </label>
            </div>

            <label className="flex flex-col text-slate-700 dark:text-slate-300 text-xs font-bold gap-1.5">
              О себе (Bio)
              <textarea
                value={bio}
                onChange={e => setBio(e.target.value)}
                className="p-3 min-h-[85px] resize-y border border-slate-200 dark:border-slate-800 rounded-xl bg-slate-50/50 dark:bg-slate-950/20 text-slate-900 dark:text-white placeholder-slate-400 dark:placeholder-slate-500 focus:outline-none focus:border-cyan-500 text-xs font-medium"
                placeholder="Расскажите о себе, своих интересах и опыте..."
              />
            </label>

            <button
              type="submit"
              disabled={updateMutation.isPending}
              className="bg-cyan-600 hover:bg-cyan-700 text-white font-bold px-5 py-2.5 rounded-xl transition-all disabled:opacity-50 self-end text-xs cursor-pointer"
            >
              {updateMutation.isPending ? 'Сохранение...' : 'Сохранить изменения'}
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
