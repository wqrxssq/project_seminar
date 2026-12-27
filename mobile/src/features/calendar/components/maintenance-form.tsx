import { zodResolver } from '@hookform/resolvers/zod';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';

import { maintenanceFormSchema, type MaintenanceFormValues } from '@/features/calendar/schemas';
import { Button } from '@/shared/ui/button';
import { TextField } from '@/shared/ui/text-field';

type MaintenanceFormProps = {
  defaultDueOn: string;
  pending: boolean;
  onSubmit: (values: MaintenanceFormValues) => Promise<void>;
};

export function MaintenanceForm({ defaultDueOn, pending, onSubmit }: MaintenanceFormProps) {
  const { t } = useTranslation();
  const { control, handleSubmit, reset, formState } = useForm<MaintenanceFormValues>({
    resolver: zodResolver(maintenanceFormSchema),
    defaultValues: { title: '', dueOn: defaultDueOn },
  });

  const submit = handleSubmit(async (values) => {
    try {
      await onSubmit(values);
      reset({ title: '', dueOn: defaultDueOn });
    } catch {
      // The screen already shows the save error; keep the typed values.
    }
  });

  const titleError = formState.errors.title ? t('calendar.errors.invalidTitle') : undefined;
  const dateError = formState.errors.dueOn ? t('calendar.errors.invalidDate') : undefined;

  return (
    <>
      <Controller
        control={control}
        name="title"
        render={({ field: { value, onChange, onBlur } }) => (
          <TextField
            label={t('calendar.maintenanceTitle')}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            error={titleError}
            maxLength={200}
          />
        )}
      />
      <Controller
        control={control}
        name="dueOn"
        render={({ field: { value, onChange, onBlur } }) => (
          <TextField
            label={t('calendar.maintenanceDue')}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            error={dateError}
            placeholder={t('calendar.maintenanceDuePlaceholder')}
          />
        )}
      />
      <Button
        label={t('calendar.addMaintenance')}
        disabled={pending}
        onPress={() => {
          void submit();
        }}
      />
    </>
  );
}
