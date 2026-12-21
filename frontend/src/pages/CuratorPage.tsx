import React from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import {
  fetchCuratorDashboard,
  fetchTelegramLogs,
  retryTelegramLog,
  runTelegramReminders,
} from '../api/smartMatching';
import { useAuth } from '../context/AuthContext';
import { useToast } from '../components/ToastProvider';
import { CuratorDashboardData, TelegramNotificationLog } from '../types';
import { ShieldAlert, FolderKanban, AlertTriangle, CheckCircle2, BellRing, RefreshCw } from 'lucide-react';

export default function CuratorPage() {
  const { userRole } = useAuth();
  const { addToast } = useToast();
  const queryClient = useQueryClient();

  const isCurator = userRole === 'curator' || userRole === 'admin';

  const { data: dashboard, isLoading, isError, error } = useQuery<CuratorDashboardData, Error>({
    queryKey: ['curatorDashboard'],
    queryFn: fetchCuratorDashboard,
    enabled: isCurator,
  });

  const { data: allLogs = [], refetch: refetchLogs } = useQuery<TelegramNotificationLog[]>({
    queryKey: ['curatorTelegramLogs'],
    queryFn: () => fetchTelegramLogs(true),
    enabled: isCurator,
  });

  const remindersMutation = useMutation({
    mutationFn: runTelegramReminders,
    onSuccess: summary => {
      addToast(
        `Планировщик выполнен: дедлайны=${summary.deadline_reminders_sent}, приглашения=${summary.invite_reminders_sent}, повторы=${summary.retried_count}`,
        'success'
      );
      refetchLogs();
    },
    onError: (err: any) => {
      addToast(err.response?.data?.error || 'Ошибка запуска напоминаний', 'error');
    },
  });

  const retryMutation = useMutation({
    mutationFn: retryTelegramLog,
    onSuccess: updated => {
      addToast(
        updated.status === 'sent' ? 'Уведомление доставлено!' : `Статус: ${updated.status} (${updated.last_error || ''})`,
        updated.status === 'sent' ? 'success' : 'error'
      );
      queryClient.invalidateQueries({ queryKey: ['curatorTelegramLogs'] });
    },
  });

  if (!isCurator) {
    return (
      <div className="p-4 sm:p-8 min-h-screen flex items-center justify-center bg-slate-50 dark:bg-slate-950">
        <div className="max-w-md w-full bg-white dark:bg-slate-900 p-8 rounded-2xl border border-rose-200 dark:border-rose-900 text-center shadow-lg">
          <ShieldAlert size={40} className="text-rose-500 mx-auto mb-3" />
          <h1 className="text-xl font-bold text-slate-900 dark:text-white m-0">Доступ ограничен</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400 mt-2">
            Кабинет куратора доступен только пользователям с ролью <b>curator</b> или <b>admin</b>.
          </p>
          <p className="text-xs text-slate-400 mt-2">Демо-вход куратора: curator@edumatch.ru / password123</p>
        </div>
      </div>
    );
  }

  return (
    <div className="p-4 sm:p-8 bg-[radial-gradient(ellipse_at_top_right,_var(--tw-gradient-stops))] from-cyan-50/20 via-slate-50 to-slate-100 dark:from-slate-950 dark:via-slate-900 dark:to-slate-950 min-h-screen">
      <div className="max-w-6xl mx-auto flex flex-col gap-6">
        {/* Header */}
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div>
            <h1 className="text-2xl sm:text-3xl font-bold text-slate-900 dark:text-white m-0 tracking-tight">
              Кабинет куратора
            </h1>
            <p className="text-sm text-slate-500 dark:text-slate-400 mt-1 mb-0">
              Контроль команд, просроченных дедлайнов, активности участников и журнала доставки Telegram-уведомлений.
            </p>
          </div>
          <button
            onClick={() => remindersMutation.mutate()}
            disabled={remindersMutation.isPending}
            className="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-sky-600 hover:bg-sky-700 text-white text-xs font-bold shadow-sm transition-colors cursor-pointer self-start sm:self-auto"
          >
            <BellRing size={15} />
            {remindersMutation.isPending ? 'Запуск...' : 'Запустить напоминания и ретраи Telegram'}
          </button>
        </div>

        {isLoading && <div className="text-cyan-600 font-semibold py-12 text-center">Загрузка аналитики...</div>}
        {isError && (
          <div className="p-4 rounded-xl bg-rose-50 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-800 text-rose-700 dark:text-rose-300 text-sm">
            Ошибка загрузки: {error?.message}
          </div>
        )}

        {dashboard && (
          <>
            {/* Summary cards */}
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              <div className="bg-white/80 dark:bg-slate-900/50 p-5 rounded-2xl border border-slate-200 dark:border-slate-800 flex items-center gap-4">
                <div className="w-11 h-11 rounded-xl bg-cyan-500/10 text-cyan-600 flex items-center justify-center">
                  <FolderKanban size={22} />
                </div>
                <div>
                  <p className="text-xs font-bold text-slate-500 uppercase m-0">Всего проектов</p>
                  <p className="text-2xl font-black text-slate-900 dark:text-white m-0">{dashboard.total_projects}</p>
                </div>
              </div>
              <div className="bg-white/80 dark:bg-slate-900/50 p-5 rounded-2xl border border-slate-200 dark:border-slate-800 flex items-center gap-4">
                <div className="w-11 h-11 rounded-xl bg-emerald-500/10 text-emerald-600 flex items-center justify-center">
                  <CheckCircle2 size={22} />
                </div>
                <div>
                  <p className="text-xs font-bold text-slate-500 uppercase m-0">Активных проектов</p>
                  <p className="text-2xl font-black text-emerald-600 dark:text-emerald-400 m-0">{dashboard.active_projects}</p>
                </div>
              </div>
              <div className="bg-white/80 dark:bg-slate-900/50 p-5 rounded-2xl border border-slate-200 dark:border-slate-800 flex items-center gap-4">
                <div className="w-11 h-11 rounded-xl bg-rose-500/10 text-rose-600 flex items-center justify-center">
                  <AlertTriangle size={22} />
                </div>
                <div>
                  <p className="text-xs font-bold text-slate-500 uppercase m-0">Просроченных</p>
                  <p className="text-2xl font-black text-rose-600 dark:text-rose-400 m-0">{dashboard.overdue_projects}</p>
                </div>
              </div>
            </div>

            {/* Projects table */}
            <div className="bg-white/80 dark:bg-slate-900/50 p-5 rounded-2xl border border-slate-200 dark:border-slate-800 flex flex-col gap-4">
              <h2 className="text-lg font-bold text-slate-900 dark:text-white m-0">Состояние проектных команд</h2>
              <div className="flex flex-col gap-3">
                {dashboard.projects.map(p => (
                  <div
                    key={p.project_id}
                    className="p-4 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50/60 dark:bg-slate-950/30 flex flex-col gap-3"
                  >
                    <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <Link
                          to={`/projects/${p.project_id}`}
                          className="text-base font-bold text-cyan-600 dark:text-cyan-400 hover:underline no-underline"
                        >
                          {p.title}
                        </Link>
                        <span
                          className={`px-2 py-0.5 rounded-full text-[11px] font-bold ${
                            p.status === 'completed'
                              ? 'bg-purple-100 text-purple-800 dark:bg-purple-950/40 dark:text-purple-300'
                              : p.is_overdue
                              ? 'bg-rose-100 text-rose-800 dark:bg-rose-950/40 dark:text-rose-300'
                              : 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950/40 dark:text-emerald-300'
                          }`}
                        >
                          {p.status === 'completed' ? 'Завершён' : p.is_overdue ? 'Просрочен' : 'Активен'}
                        </span>
                      </div>
                      <div className="flex flex-wrap gap-3 text-xs text-slate-500 dark:text-slate-400">
                        <span>Команда: <b>{p.team_size}</b></span>
                        <span>Задачи: <b>{p.total_tasks}</b> (проср: {p.overdue_tasks})</span>
                        <span>
                          Дедлайн: <b>{p.deadline ? new Date(p.deadline).toLocaleDateString('ru-RU') : '—'}</b>
                        </span>
                      </div>
                    </div>

                    {p.members.length > 0 ? (
                      <div className="flex flex-wrap gap-2">
                        {p.members.map(m => (
                          <span
                            key={m.user_id}
                            className={`px-2.5 py-1 rounded-lg text-xs border ${
                              m.is_inactive
                                ? 'bg-amber-50 border-amber-300 text-amber-800 dark:bg-amber-950/30 dark:border-amber-800 dark:text-amber-300'
                                : 'bg-white border-slate-200 text-slate-700 dark:bg-slate-900 dark:border-slate-700 dark:text-slate-300'
                            }`}
                          >
                            <b>{m.username}</b> ({m.role_title}) • задач: {m.tasks_done}, отзывов: {m.reviews_given}
                            {m.is_inactive ? ' ⚠️' : ''}
                          </span>
                        ))}
                      </div>
                    ) : (
                      <p className="text-xs text-slate-400 italic m-0">Участники ещё не утверждены.</p>
                    )}
                  </div>
                ))}
              </div>
            </div>

            {/* Global Telegram Delivery Journal */}
            <div className="bg-white/80 dark:bg-slate-900/50 p-5 rounded-2xl border border-slate-200 dark:border-slate-800 flex flex-col gap-3">
              <div className="flex items-center justify-between">
                <h2 className="text-lg font-bold text-slate-900 dark:text-white m-0">
                  Общий журнал доставки Telegram ({allLogs.length})
                </h2>
                <button
                  onClick={() => refetchLogs()}
                  className="inline-flex items-center gap-1 text-xs font-bold text-cyan-600 hover:underline bg-transparent border-none cursor-pointer"
                >
                  <RefreshCw size={13} /> Обновить
                </button>
              </div>
              {allLogs.length === 0 ? (
                <p className="text-xs text-slate-400 italic m-0">Журнал пуст.</p>
              ) : (
                <div className="overflow-x-auto rounded-xl border border-slate-200 dark:border-slate-800">
                  <table className="w-full text-left border-collapse text-xs">
                    <thead>
                      <tr className="bg-slate-50 dark:bg-slate-900/70 text-slate-500 border-b border-slate-200 dark:border-slate-800">
                        <th className="p-2.5">Пользователь</th>
                        <th className="p-2.5">Событие</th>
                        <th className="p-2.5">Статус</th>
                        <th className="p-2.5">Попытки</th>
                        <th className="p-2.5">Детали</th>
                        <th className="p-2.5 text-right">Действие</th>
                      </tr>
                    </thead>
                    <tbody>
                      {allLogs.slice(0, 25).map(log => (
                        <tr key={log.id} className="border-b border-slate-100 dark:border-slate-800/60 last:border-none">
                          <td className="p-2.5 font-semibold text-slate-800 dark:text-slate-200">
                            {log.username || `#${log.user_id || 0}`}
                          </td>
                          <td className="p-2.5 font-mono text-[11px]">{log.event_type}</td>
                          <td className="p-2.5 font-bold">{log.status}</td>
                          <td className="p-2.5">
                            {log.attempts}/{log.max_attempts}
                          </td>
                          <td className="p-2.5 max-w-xs">
                            <span className="line-clamp-1">{log.message_text.replace(/<\/?b>/g, '')}</span>
                            {log.last_error && <span className="block text-[10px] text-rose-500">{log.last_error}</span>}
                          </td>
                          <td className="p-2.5 text-right">
                            {log.status === 'failed' && log.chat_id !== 0 && (
                              <button
                                onClick={() => retryMutation.mutate(log.id)}
                                className="px-2.5 py-1 rounded bg-amber-500 hover:bg-amber-600 text-white text-[11px] font-bold cursor-pointer"
                              >
                                Повторить
                              </button>
                            )}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </div>
          </>
        )}
      </div>
    </div>
  );
}
