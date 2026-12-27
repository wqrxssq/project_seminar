import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useLocalSearchParams } from 'expo-router';
import { useMemo, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import type { Task } from '@/api/generated/models';
import {
  ApartmentsRequestError,
  fetchApartment,
  parseApartmentId,
} from '@/features/apartments/api';
import {
  CalendarRequestError,
  addMaintenanceTask,
  completeOpenMaintenanceTask,
  fetchTasks,
} from '@/features/calendar/api';
import { MaintenanceForm } from '@/features/calendar/components/maintenance-form';
import type { MaintenanceFormValues } from '@/features/calendar/schemas';
import { readingMeterTitle, taskSummary, taskTitle } from '@/features/calendar/task-label';
import { formatMonth, formatReadOn, localIsoDate, monthOf } from '@/features/meters/calendar';
import { MetersRequestError, fetchMeters } from '@/features/meters/api';
import { minTouchTarget } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

function dueLabelOf(task: Task): string {
  if (task.due_on) {
    return formatReadOn(task.due_on);
  }
  return '';
}

export function CalendarScreen() {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const params = useLocalSearchParams<{ apartmentId?: string | string[] }>();
  const apartmentId = parseApartmentId(params.apartmentId);
  const today = useMemo(() => localIsoDate(), []);
  const currentMonth = monthOf(today);
  const [actionError, setActionError] = useState<string | null>(null);

  const apartmentQuery = useQuery({
    queryKey: queryKeys.apartment(apartmentId ?? ''),
    queryFn: () => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return fetchApartment(apartmentId);
    },
    enabled: apartmentId !== null,
  });

  const metersQuery = useQuery({
    queryKey: queryKeys.meters(apartmentId ?? ''),
    queryFn: () => {
      if (!apartmentId) {
        throw new MetersRequestError(404);
      }
      return fetchMeters(apartmentId);
    },
    enabled: apartmentId !== null,
  });

  const tasksQuery = useQuery({
    queryKey: queryKeys.tasks(apartmentId ?? '', currentMonth),
    queryFn: () => {
      if (!apartmentId) {
        throw new CalendarRequestError(404);
      }
      return fetchTasks(apartmentId, currentMonth);
    },
    enabled: apartmentId !== null,
  });

  const refreshTasks = async (month = currentMonth) => {
    if (!apartmentId) {
      return;
    }
    await queryClient.invalidateQueries({ queryKey: queryKeys.tasks(apartmentId, month) });
  };

  const createMaintenance = useMutation({
    mutationFn: (values: MaintenanceFormValues) => {
      if (!apartmentId) {
        throw new CalendarRequestError(404);
      }
      return addMaintenanceTask(apartmentId, values.title, values.dueOn);
    },
    onSuccess: async (task) => {
      await refreshTasks(task.month ?? monthOf(task.due_on ?? today));
    },
  });

  const completeMaintenance = useMutation({
    mutationFn: (taskId: string) => {
      if (!apartmentId) {
        throw new CalendarRequestError(404);
      }
      return completeOpenMaintenanceTask(apartmentId, taskId);
    },
    onSuccess: async () => {
      await refreshTasks();
    },
  });

  const meters = metersQuery.data ?? [];
  const tasks = tasksQuery.data ?? [];
  const notFound =
    apartmentId === null ||
    (apartmentQuery.error instanceof ApartmentsRequestError &&
      (apartmentQuery.error.status === 404 || apartmentQuery.error.status === 403)) ||
    (metersQuery.error instanceof MetersRequestError &&
      (metersQuery.error.status === 404 || metersQuery.error.status === 403)) ||
    (tasksQuery.error instanceof CalendarRequestError &&
      (tasksQuery.error.status === 404 || tasksQuery.error.status === 403));
  const loading =
    (apartmentId !== null && apartmentQuery.isPending) ||
    (apartmentId !== null && metersQuery.isPending) ||
    (apartmentId !== null && tasksQuery.isPending);
  const loadFailed =
    (apartmentQuery.isError || metersQuery.isError || tasksQuery.isError) && !notFound;
  const busy = createMaintenance.isPending || completeMaintenance.isPending;

  return (
    <Screen>
      {apartmentId ? (
        <Link href={`/apartments/${apartmentId}`} asChild>
          <Pressable
            accessibilityRole="link"
            accessibilityLabel={t('calendar.backToPassport')}
            style={styles.link}
          >
            <Text variant="link">{t('calendar.backToPassport')}</Text>
          </Pressable>
        </Link>
      ) : null}
      {loading ? <Text>{t('calendar.loading')}</Text> : null}
      {notFound ? <Text accessibilityRole="alert">{t('calendar.errors.notFound')}</Text> : null}
      {loadFailed ? (
        <>
          <Text accessibilityRole="alert">{t('calendar.errors.load')}</Text>
          <Button
            label={t('calendar.retry')}
            onPress={() => {
              void apartmentQuery.refetch();
              void metersQuery.refetch();
              void tasksQuery.refetch();
            }}
          />
        </>
      ) : null}
      {apartmentQuery.data && metersQuery.data && tasksQuery.data ? (
        <>
          <Text variant="title" accessibilityRole="header">
            {t('calendar.title')}
          </Text>
          <Text>{t('calendar.monthLabel', { month: formatMonth(currentMonth) })}</Text>
          {tasks.length === 0 ? <Text>{t('calendar.empty')}</Text> : null}
          {tasks.map((task) => {
            const dueLabel = dueLabelOf(task);
            const summary = taskSummary(task, meters, t, dueLabel);
            const meterName = task.kind === 'reading' ? readingMeterTitle(task, meters, t) : '';
            return (
              <Card key={task.id}>
                <Text>{summary}</Text>
                {task.kind === 'payment' ? <Text>{t('calendar.paymentHint')}</Text> : null}
                {task.kind === 'payment' && apartmentId ? (
                  <Link href={`/apartments/${apartmentId}/payments`} asChild>
                    <Pressable
                      accessibilityRole="link"
                      accessibilityLabel={t('calendar.openPayment')}
                      style={styles.link}
                    >
                      <Text variant="link">{t('calendar.openPayment')}</Text>
                    </Pressable>
                  </Link>
                ) : null}
                {task.kind === 'reading' && task.meter_id && apartmentId ? (
                  <Link href={`/apartments/${apartmentId}/meters/${task.meter_id}`} asChild>
                    <Pressable
                      accessibilityRole="link"
                      accessibilityLabel={t('calendar.openMeter', { name: meterName })}
                      style={styles.link}
                    >
                      <Text variant="link">{t('calendar.openMeter', { name: meterName })}</Text>
                    </Pressable>
                  </Link>
                ) : null}
                {task.kind === 'maintenance' && task.status === 'open' ? (
                  <Button
                    label={t('calendar.completeMaintenance', { title: taskTitle(task, meters, t) })}
                    variant="secondary"
                    disabled={busy}
                    onPress={() => {
                      void (async () => {
                        setActionError(null);
                        try {
                          await completeMaintenance.mutateAsync(task.id);
                        } catch {
                          setActionError(t('calendar.errors.complete'));
                        }
                      })();
                    }}
                  />
                ) : null}
              </Card>
            );
          })}
          <Text variant="title" accessibilityRole="header">
            {t('calendar.addMaintenanceTitle')}
          </Text>
          <MaintenanceForm
            defaultDueOn={today}
            pending={busy}
            onSubmit={async (values) => {
              setActionError(null);
              try {
                await createMaintenance.mutateAsync(values);
              } catch {
                setActionError(t('calendar.errors.save'));
                throw new CalendarRequestError(400);
              }
            }}
          />
          {actionError ? <Text accessibilityRole="alert">{actionError}</Text> : null}
        </>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  link: {
    minHeight: minTouchTarget,
    minWidth: minTouchTarget,
    justifyContent: 'center',
    alignSelf: 'flex-start',
  },
});
