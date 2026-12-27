import { completeMaintenanceTask, createMaintenanceTask, listTasks } from '@/api/generated';
import type { Task } from '@/api/generated/models';

export class CalendarRequestError extends Error {
  readonly status: number;
  readonly code: string | undefined;

  constructor(status: number, code?: string) {
    super(`calendar request failed: ${status}`);
    this.name = 'CalendarRequestError';
    this.status = status;
    this.code = code;
  }
}

function errorCode(data: unknown): string | undefined {
  if (typeof data !== 'object' || data === null || !('error' in data)) {
    return undefined;
  }
  const error = data.error;
  if (typeof error !== 'object' || error === null || !('code' in error)) {
    return undefined;
  }
  return typeof error.code === 'string' ? error.code : undefined;
}

export async function fetchTasks(apartmentId: string, month: string): Promise<Task[]> {
  const result = await listTasks(apartmentId, { month });
  if (result.status !== 200) {
    throw new CalendarRequestError(result.status, errorCode(result.data));
  }
  return result.data.tasks;
}

export async function addMaintenanceTask(
  apartmentId: string,
  title: string,
  dueOn: string,
): Promise<Task> {
  const result = await createMaintenanceTask(apartmentId, { title, due_on: dueOn });
  if (result.status !== 201) {
    throw new CalendarRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}

export async function completeOpenMaintenanceTask(
  apartmentId: string,
  taskId: string,
): Promise<Task> {
  const result = await completeMaintenanceTask(apartmentId, taskId);
  if (result.status !== 200) {
    throw new CalendarRequestError(result.status, errorCode(result.data));
  }
  return result.data;
}
