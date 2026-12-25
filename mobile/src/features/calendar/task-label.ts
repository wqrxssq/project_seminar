import type { TFunction } from 'i18next';

import type { Meter, Task } from '@/api/generated/models';
import { meterKindKey, meterTitle } from '@/features/meters/meter-label';

export function statusLabel(status: Task['status'], t: TFunction): string {
  return status === 'open' ? t('calendar.statusOpen') : t('calendar.statusClosed');
}

export function readingMeterTitle(task: Task, meters: Meter[], t: TFunction): string {
  const meter = meters.find((item) => item.id === task.meter_id);
  if (!meter) {
    return t('calendar.unknownMeter');
  }
  return meterTitle(meter, t(meterKindKey(meter.kind)));
}

export function taskTitle(task: Task, meters: Meter[], t: TFunction): string {
  if (task.kind === 'reading') {
    return t('calendar.readingTask', { name: readingMeterTitle(task, meters, t) });
  }
  if (task.kind === 'payment') {
    return t('calendar.paymentTask');
  }
  return task.title?.trim() ? task.title : t('calendar.maintenanceFallback');
}

export function taskSummary(task: Task, meters: Meter[], t: TFunction, dueLabel: string): string {
  return t('calendar.taskSummary', {
    title: taskTitle(task, meters, t),
    status: statusLabel(task.status, t),
    date: dueLabel,
  });
}
