import { zodResolver } from '@hookform/resolvers/zod';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';

import { readingFormSchema, type ReadingFormValues } from '@/features/meters/schemas';
import { Button } from '@/shared/ui/button';
import { TextField } from '@/shared/ui/text-field';

type ReadingFormProps = {
  defaultReadOn: string;
  pending: boolean;
  onSubmit: (values: ReadingFormValues) => Promise<void>;
};

export function ReadingForm({ defaultReadOn, pending, onSubmit }: ReadingFormProps) {
  const { t } = useTranslation();
  const { control, handleSubmit, reset, formState } = useForm<ReadingFormValues>({
    resolver: zodResolver(readingFormSchema),
    defaultValues: { value: '', readOn: defaultReadOn },
  });

  const submit = handleSubmit(async (values) => {
    try {
      await onSubmit(values);
      reset({ value: '', readOn: defaultReadOn });
    } catch {
      // The screen already shows the save error; keep the typed values.
    }
  });

  const valueError = formState.errors.value ? t('meters.errors.invalidValue') : undefined;
  const dateError = formState.errors.readOn ? t('meters.errors.invalidDate') : undefined;

  return (
    <>
      <Controller
        control={control}
        name="value"
        render={({ field: { value, onChange, onBlur } }) => (
          <TextField
            label={t('meters.readingValue')}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            error={valueError}
            keyboardType="decimal-pad"
          />
        )}
      />
      <Controller
        control={control}
        name="readOn"
        render={({ field: { value, onChange, onBlur } }) => (
          <TextField
            label={t('meters.readingDate')}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            error={dateError}
            placeholder={t('meters.readingDatePlaceholder')}
          />
        )}
      />
      <Button
        label={t('meters.submitReading')}
        disabled={pending}
        onPress={() => {
          void submit();
        }}
      />
    </>
  );
}
