import React, { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  fetchTelegramStatus,
  generateTelegramLink,
  unlinkTelegram,
  updateTelegramPreferences,
  fetchTelegramLogs,
  retryTelegramLog,
  simulateTelegramUpdate,
} from '../api/smartMatching';
import { TelegramStatus, TelegramLinkResponse, TelegramNotificationLog, Invite } from '../types';
import { useToast } from './ToastProvider';
import { useAuth } from '../context/AuthContext';
import { Send, Link2, Bell, BellOff, RefreshCw, Unlink, Terminal, Copy, CheckCircle2, XCircle, Clock } from 'lucide-react';

interface TelegramBotCardProps {
  pendingInvites?: Invite[];
}

export const TelegramBotCard: React.FC<TelegramBotCardProps> = ({ pendingInvites = [] }) => {
  const { addToast } = useToast();
  const { userId, accessToken } = useAuth();
  const queryClient = useQueryClient();
  const [linkData, setLinkData] = useState<TelegramLinkResponse | null>(null);
  const [botConsoleOutput, setBotConsoleOutput] = useState<string[]>([]);
  const [showConsole, setShowConsole] = useState(false);

  const { data: status, isLoading, isError, refetch: refetchStatus } = useQuery<TelegramStatus>({
    queryKey: ['telegramStatus', userId],
    queryFn: fetchTelegramStatus,
    enabled: Boolean(userId && accessToken),
    retry: 1,
  });

  const { data: logs = [], refetch: refetchLogs } = useQuery<TelegramNotificationLog[]>({
    queryKey: ['telegramLogs', userId],
    queryFn: () => fetchTelegramLogs(false),
    enabled: Boolean(userId && accessToken),
    retry: 1,
  });

  const linkMutation = useMutation({
    mutationFn: generateTelegramLink,
    onSuccess: data => {
      setLinkData(data);
      addToast('Одноразовая ссылка привязки Telegram создана!', 'success');
    },
    onError: (err: any) => {
      addToast(err.response?.data?.error || 'Не удалось создать ссылку', 'error');
    },
  });

  const unlinkMutation = useMutation({
    mutationFn: unlinkTelegram,
    onSuccess: () => {
      setLinkData(null);
      addToast('Telegram отвязан от профиля', 'success');
      queryClient.invalidateQueries({ queryKey: ['telegramStatus'] });
    },
  });

  const prefMutation = useMutation({
    mutationFn: updateTelegramPreferences,
    onSuccess: data => {
      addToast(data.enabled ? 'Telegram-уведомления включены (/on)' : 'Telegram-уведомления отключены (/off)', 'success');
      queryClient.invalidateQueries({ queryKey: ['telegramStatus'] });
    },
  });

  const retryMutation = useMutation({
    mutationFn: retryTelegramLog,
    onSuccess: updated => {
      addToast(
        updated.status === 'sent'
          ? 'Уведомление успешно доставлено!'
          : `Повторная попытка (${updated.attempts}/${updated.max_attempts}): ${updated.last_error || updated.status}`,
        updated.status === 'sent' ? 'success' : 'error'
      );
      refetchLogs();
    },
    onError: (err: any) => {
      addToast(err.response?.data?.error || 'Ошибка повторной отправки', 'error');
    },
  });

  const simulateMutation = useMutation({
    mutationFn: simulateTelegramUpdate,
    onSuccess: (res, vars) => {
      const label = vars.command || `[Кнопка: ${vars.callback_data}]`;
      setBotConsoleOutput(prev => [`> ${label}\n${res.reply}`, ...prev].slice(0, 8));
      queryClient.invalidateQueries({ queryKey: ['telegramStatus'] });
      queryClient.invalidateQueries({ queryKey: ['telegramLogs'] });
      queryClient.invalidateQueries({ queryKey: ['myInvites'] });
      queryClient.invalidateQueries({ queryKey: ['my-projects'] });
      queryClient.invalidateQueries({ queryKey: ['projectRoles'] });
      if (vars.command?.startsWith('/start ')) {
        setLinkData(null);
        addToast('Telegram привязан через одноразовый токен!', 'success');
      }
    },
    onError: (err: any) => {
      addToast(err.response?.data?.error || 'Ошибка команды бота', 'error');
    },
  });

  const copyLink = () => {
    if (!linkData) return;
    navigator.clipboard.writeText(linkData.deep_link);
    addToast('Ссылка скопирована в буфер обмена', 'success');
  };

  const statusBadge = (st: TelegramNotificationLog['status']) => {
    switch (st) {
      case 'sent':
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold bg-emerald-100 text-emerald-800 dark:bg-emerald-950/50 dark:text-emerald-300">
            <CheckCircle2 size={11} /> Доставлено
          </span>
        );
      case 'failed':
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold bg-rose-100 text-rose-800 dark:bg-rose-950/50 dark:text-rose-300">
            <XCircle size={11} /> Ошибка
          </span>
        );
      case 'skipped':
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-400">
            Пропущено
          </span>
        );
      default:
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] font-bold bg-amber-100 text-amber-800 dark:bg-amber-950/50 dark:text-amber-300">
            <Clock size={11} /> Ожидает
          </span>
        );
    }
  };

  return (
    <div className="my-6 pt-6 border-t border-gray-100 dark:border-gray-800 flex flex-col gap-4">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <div className="w-9 h-9 rounded-xl bg-sky-500/15 text-sky-600 dark:text-sky-400 flex items-center justify-center shrink-0">
            <Send size={18} />
          </div>
          <div>
            <h3 className="text-base font-bold text-gray-900 dark:text-white m-0">
              Telegram-бот приглашений и уведомлений
            </h3>
            <p className="text-xs text-gray-500 dark:text-gray-400 m-0">
              Принимайте приглашения кнопкой в Telegram, получайте напоминания о дедлайнах и управляйте через /projects, /invites, /on, /off.
            </p>
          </div>
        </div>

        <button
          type="button"
          onClick={() => setShowConsole(prev => !prev)}
          className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold border border-slate-200 dark:border-slate-700 text-slate-600 dark:text-slate-300 hover:border-sky-500 hover:text-sky-600 transition-colors cursor-pointer self-start sm:self-auto"
        >
          <Terminal size={14} />
          {showConsole ? 'Скрыть консоль бота' : 'Тест команд бота'}
        </button>
      </div>

      {/* Binding status box */}
      <div className="p-4 rounded-xl border border-sky-200/70 dark:border-sky-900/60 bg-sky-50/40 dark:bg-sky-950/20 flex flex-col gap-3">
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div className="text-xs">
            {isLoading ? (
              <span className="text-slate-500 dark:text-slate-400">Проверяем статус привязки Telegram...</span>
            ) : isError ? (
              <div className="flex flex-col gap-1">
                <span className="font-bold text-amber-700 dark:text-amber-300">
                  Не удалось загрузить статус Telegram с сервера
                </span>
                <button
                  type="button"
                  onClick={() => refetchStatus()}
                  className="text-left text-xs font-semibold text-sky-600 hover:underline bg-transparent border-none p-0 cursor-pointer"
                >
                  Попробовать снова
                </button>
              </div>
            ) : status?.linked ? (
              <div className="flex flex-col gap-0.5">
                <span className="font-bold text-emerald-700 dark:text-emerald-300">
                  ✓ Привязан к Telegram {status.telegram_username ? `@${status.telegram_username}` : ''} (chat_id: {status.telegram_chat_id})
                </span>
                <span className="text-slate-500 dark:text-slate-400">
                  Уведомления: <b>{status.notifications_enabled ? 'включены (/on)' : 'отключены (/off)'}</b>
                  {!status.bot_configured && ' • Режим без TELEGRAM_BOT_TOKEN (доступен симулятор и журнал)'}
                </span>
              </div>
            ) : (
              <div className="flex flex-col gap-0.5">
                <span className="font-bold text-slate-800 dark:text-slate-200">Telegram ещё не привязан</span>
                <span className="text-slate-500 dark:text-slate-400">
                  Сгенерируйте одноразовую ссылку и откройте её в боте @{status?.bot_username || 'EduMatchNotifyBot'}.
                </span>
              </div>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-2">
            {status?.linked ? (
              <>
                <button
                  type="button"
                  onClick={() => prefMutation.mutate(!status.notifications_enabled)}
                  disabled={prefMutation.isPending}
                  className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-bold bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:border-sky-500 cursor-pointer"
                >
                  {status.notifications_enabled ? <BellOff size={13} /> : <Bell size={13} />}
                  {status.notifications_enabled ? 'Отключить (/off)' : 'Включить (/on)'}
                </button>
                <button
                  type="button"
                  onClick={() => unlinkMutation.mutate()}
                  disabled={unlinkMutation.isPending}
                  className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-bold bg-rose-50 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-800 text-rose-600 dark:text-rose-300 hover:bg-rose-100 cursor-pointer"
                >
                  <Unlink size={13} />
                  Отвязать
                </button>
              </>
            ) : (
              <button
                type="button"
                onClick={() => linkMutation.mutate()}
                disabled={linkMutation.isPending}
                className="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg text-xs font-bold bg-sky-600 hover:bg-sky-700 text-white transition-colors cursor-pointer"
              >
                <Link2 size={14} />
                {linkMutation.isPending ? 'Генерация...' : 'Привязать Telegram'}
              </button>
            )}
          </div>
        </div>

        {/* One-time deep link box */}
        {linkData && (
          <div className="p-3 rounded-lg bg-white dark:bg-slate-900 border border-sky-200 dark:border-sky-800 flex flex-col gap-2">
            <p className="text-xs font-bold text-slate-800 dark:text-slate-100 m-0">
              Одноразовая ссылка привязки (действительна до {new Date(linkData.expires_at).toLocaleTimeString('ru-RU')}):
            </p>
            <div className="flex flex-col sm:flex-row gap-2">
              <input
                type="text"
                readOnly
                value={linkData.deep_link}
                className="flex-1 text-xs p-2 rounded-lg bg-slate-50 dark:bg-slate-950 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 font-mono"
              />
              <div className="flex gap-2">
                <button
                  type="button"
                  onClick={copyLink}
                  className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-bold border border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-700 dark:text-slate-200 cursor-pointer"
                >
                  <Copy size={13} /> Копировать
                </button>
                <a
                  href={linkData.deep_link}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-bold bg-sky-600 text-white hover:bg-sky-700 no-underline"
                >
                  Открыть в Telegram
                </a>
                <button
                  type="button"
                  onClick={() => simulateMutation.mutate({ command: `/start ${linkData.token}` })}
                  disabled={simulateMutation.isPending}
                  className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-bold bg-emerald-600 hover:bg-emerald-700 text-white cursor-pointer"
                  title="Эмулировать переход по одноразовой ссылке /start <token> для локальной проверки"
                >
                  Подтвердить (демо)
                </button>
              </div>
            </div>
          </div>
        )}
      </div>

      {/* Interactive Bot Command Console (for live testing / demo) */}
      {showConsole && (
        <div className="p-4 rounded-xl border border-slate-200 dark:border-slate-700 bg-slate-950 text-slate-100 flex flex-col gap-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="text-xs font-bold text-sky-400">Консоль команд Telegram-бота (@{status?.bot_username})</span>
            <div className="flex flex-wrap gap-1.5">
              {['/projects', '/invites', '/on', '/off', '/help'].map(cmd => (
                <button
                  key={cmd}
                  type="button"
                  onClick={() => simulateMutation.mutate({ command: cmd })}
                  disabled={simulateMutation.isPending}
                  className="px-2.5 py-1 rounded-md text-[11px] font-mono font-bold bg-slate-800 hover:bg-sky-700 text-sky-200 border border-slate-700 cursor-pointer"
                >
                  {cmd}
                </button>
              ))}
            </div>
          </div>

          {pendingInvites.length > 0 && status?.linked && (
            <div className="flex flex-col gap-1.5 border-t border-slate-800 pt-2">
              <span className="text-[11px] text-slate-400">Inline-кнопки для активных приглашений:</span>
              {pendingInvites.map(inv => (
                <div key={inv.id} className="flex flex-wrap items-center justify-between gap-2 text-xs bg-slate-900 p-2 rounded-lg">
                  <span>
                    📩 {inv.project_title} — {inv.role_title}
                  </span>
                  <div className="flex gap-1.5">
                    <button
                      type="button"
                      onClick={() => simulateMutation.mutate({ callback_data: `invite:accept:${inv.id}` })}
                      className="px-2.5 py-1 rounded bg-emerald-600 hover:bg-emerald-700 text-white text-[11px] font-bold cursor-pointer"
                    >
                      ✅ Принять
                    </button>
                    <button
                      type="button"
                      onClick={() => simulateMutation.mutate({ callback_data: `invite:reject:${inv.id}` })}
                      className="px-2.5 py-1 rounded bg-rose-600 hover:bg-rose-700 text-white text-[11px] font-bold cursor-pointer"
                    >
                      ❌ Отказаться
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}

          {botConsoleOutput.length > 0 && (
            <div className="flex flex-col gap-2 max-h-56 overflow-y-auto font-mono text-[11px]">
              {botConsoleOutput.map((line, i) => (
                <pre
                  key={i}
                  className="m-0 p-2.5 rounded-lg bg-slate-900 border border-slate-800 whitespace-pre-wrap text-emerald-300"
                >
                  {line.replace(/<\/?b>/g, '')}
                </pre>
              ))}
            </div>
          )}
        </div>
      )}

      {/* Delivery Journal */}
      <div className="flex flex-col gap-2">
        <div className="flex items-center justify-between">
          <h4 className="text-xs font-bold text-gray-500 uppercase tracking-wider m-0">
            Журнал уведомлений Telegram ({logs.length})
          </h4>
          <button
            type="button"
            onClick={() => refetchLogs()}
            className="inline-flex items-center gap-1 text-xs font-semibold text-cyan-600 hover:underline bg-transparent border-none cursor-pointer"
          >
            <RefreshCw size={12} /> Обновить
          </button>
        </div>

        {logs.length === 0 ? (
          <p className="text-xs text-gray-400 italic m-0">
            Записей пока нет. Как только придёт приглашение или напоминание, статус доставки отобразится здесь.
          </p>
        ) : (
          <div className="overflow-x-auto rounded-xl border border-slate-200 dark:border-slate-800">
            <table className="w-full text-left border-collapse text-xs">
              <thead>
                <tr className="bg-slate-50 dark:bg-slate-900/70 text-slate-500 dark:text-slate-400 border-b border-slate-200 dark:border-slate-800">
                  <th className="p-2.5 font-bold">Событие</th>
                  <th className="p-2.5 font-bold">Статус</th>
                  <th className="p-2.5 font-bold">Попытки</th>
                  <th className="p-2.5 font-bold">Сообщение / Ошибка</th>
                  <th className="p-2.5 font-bold text-right">Действие</th>
                </tr>
              </thead>
              <tbody>
                {logs.slice(0, 10).map(log => (
                  <tr key={log.id} className="border-b border-slate-100 dark:border-slate-800/60 last:border-none">
                    <td className="p-2.5 font-mono text-[11px] text-slate-700 dark:text-slate-300">{log.event_type}</td>
                    <td className="p-2.5">{statusBadge(log.status)}</td>
                    <td className="p-2.5 text-slate-600 dark:text-slate-400">
                      {log.attempts}/{log.max_attempts}
                    </td>
                    <td className="p-2.5 max-w-xs">
                      <p className="m-0 text-slate-700 dark:text-slate-200 line-clamp-2">
                        {log.message_text.replace(/<\/?b>/g, '')}
                      </p>
                      {log.last_error && (
                        <p className="m-0 mt-0.5 text-[10px] text-rose-500">{log.last_error}</p>
                      )}
                    </td>
                    <td className="p-2.5 text-right">
                      {log.status === 'failed' && log.chat_id !== 0 && (
                        <button
                          type="button"
                          onClick={() => retryMutation.mutate(log.id)}
                          disabled={retryMutation.isPending}
                          className="px-2.5 py-1 rounded-lg bg-amber-500 hover:bg-amber-600 text-white text-[11px] font-bold cursor-pointer"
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
    </div>
  );
};
