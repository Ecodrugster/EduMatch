import React, { useState } from 'react';
import { createPortal } from 'react-dom';
import { DragDropContext, Droppable, Draggable, DropResult } from '@hello-pangea/dnd';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { fetchTasks, createTask, updateTaskStatus, deleteTask, Task } from '../api/tasks';
import { getProject } from '../api/projects';
import { getMembersByProject } from '../api/applications';
import { fetchUser } from '../api/users';
import { useToast } from './ToastProvider';
import { User, ChevronLeft, ChevronRight, GripVertical, Trash2 } from 'lucide-react';

interface KanbanBoardProps {
  projectId: number;
}

const COLUMNS = [
  { id: 'TODO', title: 'В планах', accent: 'border-slate-300 dark:border-slate-700', badge: 'bg-slate-200 text-slate-700 dark:bg-slate-700 dark:text-slate-200' },
  { id: 'IN_PROGRESS', title: 'В работе', accent: 'border-cyan-400/70 dark:border-cyan-700', badge: 'bg-cyan-100 text-cyan-800 dark:bg-cyan-950 dark:text-cyan-300' },
  { id: 'DONE', title: 'Готово', accent: 'border-emerald-400/70 dark:border-emerald-700', badge: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300' },
] as const;

const COLUMN_IDS = COLUMNS.map(c => c.id);

function reorderTasksInList(tasks: Task[], taskId: number, targetStatus: string, targetIndex?: number): Task[] {
  const moving = tasks.find(t => t.id === taskId);
  if (!moving) return tasks;

  const updatedMoving: Task = { ...moving, status: targetStatus };
  const withoutMoving = tasks.filter(t => t.id !== taskId);

  if (targetIndex === undefined) {
    return [...withoutMoving, updatedMoving];
  }

  // Reconstruct column buckets preserving order and insert moving card at targetIndex
  const buckets: Record<string, Task[]> = { TODO: [], IN_PROGRESS: [], DONE: [] };
  const other: Task[] = [];
  for (const t of withoutMoving) {
    const key = t.status.toUpperCase();
    if (buckets[key]) {
      buckets[key].push(t);
    } else {
      other.push(t);
    }
  }

  const destKey = targetStatus.toUpperCase();
  const destList = buckets[destKey] || [];
  const safeIndex = Math.max(0, Math.min(targetIndex, destList.length));
  destList.splice(safeIndex, 0, updatedMoving);
  buckets[destKey] = destList;

  return [...buckets.TODO, ...buckets.IN_PROGRESS, ...buckets.DONE, ...other];
}

export const KanbanBoard: React.FC<KanbanBoardProps> = ({ projectId }) => {
  const queryClient = useQueryClient();
  const { addToast } = useToast();
  const [newTaskTitle, setNewTaskTitle] = useState('');
  const [newTaskAssignee, setNewTaskAssignee] = useState<number | undefined>(undefined);

  const { data: tasks = [], isLoading } = useQuery<Task[]>({
    queryKey: ['tasks', projectId],
    queryFn: () => fetchTasks(projectId),
    enabled: projectId > 0,
  });

  const { data: members = [] } = useQuery({
    queryKey: ['members', projectId],
    queryFn: () => getMembersByProject(projectId),
    enabled: projectId > 0,
  });

  const { data: project } = useQuery({
    queryKey: ['project', projectId],
    queryFn: () => getProject(projectId),
    enabled: projectId > 0,
  });

  const { data: owner } = useQuery({
    queryKey: ['user', project?.owner_id],
    queryFn: () => fetchUser(project!.owner_id),
    enabled: !!project?.owner_id,
  });

  const assignees = React.useMemo(() => {
    const list: { id: number; username: string }[] = [];
    if (owner) {
      list.push({ id: Number(owner.id), username: `${owner.username} (Создатель)` });
    }
    members.forEach(m => {
      if (owner && Number(m.user_id) === Number(owner.id)) return;
      list.push({ id: Number(m.user_id), username: m.username || `Пользователь #${m.user_id}` });
    });
    return list;
  }, [owner, members]);

  const getAssigneeName = (userId: number) => {
    if (owner && Number(owner.id) === Number(userId)) return `${owner.username} (Создатель)`;
    const member = members.find(m => Number(m.user_id) === Number(userId));
    if (member) return member.username || `Пользователь #${userId}`;
    return `Пользователь #${userId}`;
  };

  const updateStatusMutation = useMutation({
    mutationKey: ['updateTaskStatus', projectId],
    mutationFn: ({ id, status }: { id: number; status: string; targetIndex?: number }) =>
      updateTaskStatus(id, status),
    onMutate: async ({ id, status, targetIndex }) => {
      await queryClient.cancelQueries({ queryKey: ['tasks', projectId] });
      const previousTasks = queryClient.getQueryData<Task[]>(['tasks', projectId]) || [];
      queryClient.setQueryData<Task[]>(['tasks', projectId], old =>
        reorderTasksInList(old || [], id, status, targetIndex)
      );
      return { previousTasks };
    },
    onError: (_err, _vars, context) => {
      addToast('Ошибка обновления статуса задачи', 'error');
      if (context?.previousTasks) {
        queryClient.setQueryData(['tasks', projectId], context.previousTasks);
      }
    },
    onSettled: () => {
      // Only refetch from server once all concurrent drag mutations settle so fast drags never snap back
      if (queryClient.isMutating({ mutationKey: ['updateTaskStatus', projectId] }) <= 1) {
        queryClient.invalidateQueries({ queryKey: ['tasks', projectId] });
      }
    },
  });

  const createMutation = useMutation({
    mutationFn: (params: { title: string; assigned_to?: number }) =>
      createTask(projectId, { title: params.title, description: '', assigned_to: params.assigned_to }),
    onSuccess: () => {
      setNewTaskTitle('');
      setNewTaskAssignee(undefined);
      queryClient.invalidateQueries({ queryKey: ['tasks', projectId] });
      addToast('Задача добавлена', 'success');
    },
    onError: () => addToast('Ошибка создания задачи', 'error'),
  });

  const deleteMutation = useMutation({
    mutationFn: deleteTask,
    onMutate: async taskId => {
      await queryClient.cancelQueries({ queryKey: ['tasks', projectId] });
      const previousTasks = queryClient.getQueryData<Task[]>(['tasks', projectId]) || [];
      queryClient.setQueryData<Task[]>(['tasks', projectId], old => (old || []).filter(t => t.id !== taskId));
      return { previousTasks };
    },
    onError: (_err, _taskId, context) => {
      addToast('Ошибка удаления задачи', 'error');
      if (context?.previousTasks) {
        queryClient.setQueryData(['tasks', projectId], context.previousTasks);
      }
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ['tasks', projectId] });
    },
  });

  const handleDragEnd = (result: DropResult) => {
    const { destination, source, draggableId } = result;
    if (!destination) return;
    if (destination.droppableId === source.droppableId && destination.index === source.index) return;

    const taskId = parseInt(draggableId, 10);
    const newStatus = destination.droppableId;

    if (destination.droppableId === source.droppableId) {
      // Reordering within the same column — update local cache smoothly without unnecessary PATCH
      queryClient.setQueryData<Task[]>(['tasks', projectId], old =>
        reorderTasksInList(old || [], taskId, newStatus, destination.index)
      );
      return;
    }

    updateStatusMutation.mutate({ id: taskId, status: newStatus, targetIndex: destination.index });
  };

  const moveTaskStep = (task: Task, delta: -1 | 1) => {
    const currentIdx = COLUMN_IDS.indexOf(task.status.toUpperCase() as typeof COLUMN_IDS[number]);
    if (currentIdx === -1) return;
    const nextIdx = currentIdx + delta;
    if (nextIdx < 0 || nextIdx >= COLUMN_IDS.length) return;
    updateStatusMutation.mutate({ id: task.id, status: COLUMN_IDS[nextIdx] });
  };

  const handleCreateTask = (e: React.FormEvent) => {
    e.preventDefault();
    if (newTaskTitle.trim()) {
      createMutation.mutate({ title: newTaskTitle.trim(), assigned_to: newTaskAssignee });
    }
  };

  if (isLoading) return <div className="text-gray-500 dark:text-gray-300 py-8 text-center">Загрузка задач...</div>;

  return (
    <div className="flex flex-col gap-4 w-full">
      <form onSubmit={handleCreateTask} className="flex gap-2 items-center flex-wrap">
        <input
          type="text"
          value={newTaskTitle}
          onChange={e => setNewTaskTitle(e.target.value)}
          placeholder="Новая задача..."
          className="flex-1 min-w-[200px] p-2.5 rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white text-sm focus:outline-none focus:border-cyan-500"
        />
        <select
          value={newTaskAssignee || ''}
          onChange={e => setNewTaskAssignee(e.target.value ? Number(e.target.value) : undefined)}
          className="p-2.5 rounded-xl border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-slate-900 dark:text-white text-sm max-w-[240px]"
        >
          <option value="">Назначить исполнителя...</option>
          {assignees.map(a => (
            <option key={a.id} value={a.id}>
              {a.username}
            </option>
          ))}
        </select>
        <button
          type="submit"
          disabled={createMutation.isPending || !newTaskTitle.trim()}
          className="bg-cyan-600 hover:bg-cyan-500 disabled:opacity-50 text-white px-4 py-2.5 rounded-xl font-bold text-sm cursor-pointer transition-colors"
        >
          Добавить
        </button>
      </form>

      <DragDropContext onDragEnd={handleDragEnd}>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-4 items-start w-full">
          {COLUMNS.map((col, colIdx) => {
            const colTasks = tasks.filter(t => t.status.toUpperCase() === col.id);
            return (
              <div
                key={col.id}
                className={`w-full bg-slate-100/80 dark:bg-slate-800/50 p-3.5 rounded-xl border-t-4 ${col.accent} border border-slate-200 dark:border-slate-700`}
              >
                <div className="flex items-center justify-between mb-3">
                  <h3 className="m-0 font-bold text-sm text-slate-700 dark:text-slate-200">{col.title}</h3>
                  <span className={`px-2 py-0.5 rounded-full text-xs font-bold ${col.badge}`}>
                    {colTasks.length}
                  </span>
                </div>

                <Droppable droppableId={col.id}>
                  {(provided, dropSnapshot) => (
                    <div
                      ref={provided.innerRef}
                      {...provided.droppableProps}
                      className={`flex flex-col gap-2.5 min-h-[220px] p-1.5 rounded-lg transition-colors ${
                        dropSnapshot.isDraggingOver
                          ? 'bg-cyan-500/10 ring-2 ring-dashed ring-cyan-500/60'
                          : 'bg-transparent'
                      }`}
                    >
                      {colTasks.map((task, index) => (
                        <Draggable key={task.id} draggableId={task.id.toString()} index={index}>
                          {(dragProvided, dragSnapshot) => {
                            const card = (
                              <div
                                ref={dragProvided.innerRef}
                                {...dragProvided.draggableProps}
                                {...dragProvided.dragHandleProps}
                                style={dragProvided.draggableProps.style}
                                className={`p-3 bg-white dark:bg-slate-800 rounded-xl border text-slate-800 dark:text-slate-100 flex flex-col gap-2 select-none group ${
                                  dragSnapshot.isDragging
                                    ? 'shadow-2xl ring-2 ring-cyan-500 border-cyan-500 z-[9999]'
                                    : 'shadow-sm border-slate-200 dark:border-slate-700 hover:border-cyan-400/70'
                                }`}
                              >
                                <div className="flex items-start justify-between gap-2">
                                  <div className="flex items-start gap-2 min-w-0">
                                    <GripVertical size={15} className="text-slate-400 shrink-0 mt-0.5 cursor-grab" />
                                    <span className="font-semibold text-sm leading-snug break-words">{task.title}</span>
                                  </div>
                                  <button
                                    type="button"
                                    onClick={e => {
                                      e.stopPropagation();
                                      deleteMutation.mutate(task.id);
                                    }}
                                    className="text-slate-400 hover:text-rose-500 p-1 rounded bg-transparent border-none cursor-pointer shrink-0"
                                    title="Удалить задачу"
                                  >
                                    <Trash2 size={13} />
                                  </button>
                                </div>

                                <div className="flex items-center justify-between gap-2 pt-1 border-t border-slate-100 dark:border-slate-700/60">
                                  {task.assigned_to ? (
                                    <span className="text-[11px] text-cyan-600 dark:text-cyan-400 font-medium flex items-center gap-1 truncate">
                                      <User size={11} className="shrink-0" />
                                      <span className="truncate">{getAssigneeName(task.assigned_to)}</span>
                                    </span>
                                  ) : (
                                    <span className="text-[11px] text-slate-400">Без исполнителя</span>
                                  )}

                                  <div className="flex items-center gap-1 shrink-0">
                                    {colIdx > 0 && (
                                      <button
                                        type="button"
                                        onClick={e => {
                                          e.stopPropagation();
                                          moveTaskStep(task, -1);
                                        }}
                                        className="p-1 rounded-md bg-slate-100 dark:bg-slate-700 hover:bg-cyan-500 hover:text-white text-slate-600 dark:text-slate-300 border-none cursor-pointer"
                                        title={`Перенести в «${COLUMNS[colIdx - 1].title}»`}
                                      >
                                        <ChevronLeft size={13} />
                                      </button>
                                    )}
                                    {colIdx < COLUMNS.length - 1 && (
                                      <button
                                        type="button"
                                        onClick={e => {
                                          e.stopPropagation();
                                          moveTaskStep(task, 1);
                                        }}
                                        className="p-1 rounded-md bg-slate-100 dark:bg-slate-700 hover:bg-cyan-500 hover:text-white text-slate-600 dark:text-slate-300 border-none cursor-pointer"
                                        title={`Перенести в «${COLUMNS[colIdx + 1].title}»`}
                                      >
                                        <ChevronRight size={13} />
                                      </button>
                                    )}
                                  </div>
                                </div>
                              </div>
                            );

                            return dragSnapshot.isDragging ? createPortal(card, document.body) : card;
                          }}
                        </Draggable>
                      ))}
                      {provided.placeholder}
                      {colTasks.length === 0 && !dropSnapshot.isDraggingOver && (
                        <div className="text-center text-xs text-slate-400 dark:text-slate-500 py-8 border border-dashed border-slate-300 dark:border-slate-700 rounded-lg">
                          Перетащите задачу сюда
                        </div>
                      )}
                    </div>
                  )}
                </Droppable>
              </div>
            );
          })}
        </div>
      </DragDropContext>
    </div>
  );
};
