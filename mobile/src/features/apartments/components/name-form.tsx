import { zodResolver } from '@hookform/resolvers/zod';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';

import { passportNameSchema, type PassportNameForm } from '@/features/apartments/schemas';
import { Button } from '@/shared/ui/button';
import { TextField } from '@/shared/ui/text-field';

type NameFormProps = {
  nameLabel: string;
  submitLabel: string;
  defaultName?: string;
  pending: boolean;
  onSubmit: (name: string) => Promise<void>;
  onCancel?: () => void;
  cancelLabel?: string;
};

export function NameForm({
  nameLabel,
  submitLabel,
  defaultName = '',
  pending,
  onSubmit,
  onCancel,
  cancelLabel,
}: NameFormProps) {
  const { t } = useTranslation();
  const { control, handleSubmit, reset, formState } = useForm<PassportNameForm>({
    resolver: zodResolver(passportNameSchema),
    defaultValues: { name: defaultName },
  });

  const submit = handleSubmit(async (values) => {
    await onSubmit(values.name);
    reset({ name: defaultName });
  });

  const nameError = formState.errors.name ? t('apartments.errors.invalidName') : undefined;

  return (
    <>
      <Controller
        control={control}
        name="name"
        render={({ field: { value, onChange, onBlur } }) => (
          <TextField
            label={nameLabel}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            error={nameError}
            maxLength={200}
          />
        )}
      />
      <Button
        label={submitLabel}
        disabled={pending}
        onPress={() => {
          void submit();
        }}
      />
      {onCancel && cancelLabel ? (
        <Button label={cancelLabel} variant="secondary" disabled={pending} onPress={onCancel} />
      ) : null}
    </>
  );
}
