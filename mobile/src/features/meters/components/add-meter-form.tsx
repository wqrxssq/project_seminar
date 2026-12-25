import { zodResolver } from '@hookform/resolvers/zod';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';

import type { CreateMeterRequestKind } from '@/api/generated/models';
import { meterKindKey } from '@/features/meters/meter-label';
import { customMeterSchema, type CustomMeterForm } from '@/features/meters/schemas';
import { Button } from '@/shared/ui/button';
import { TextField } from '@/shared/ui/text-field';

const readyKinds: Exclude<CreateMeterRequestKind, 'custom'>[] = [
  'electricity',
  'cold_water',
  'hot_water',
  'gas',
];

type AddMeterFormProps = {
  pending: boolean;
  onAddReady: (kind: Exclude<CreateMeterRequestKind, 'custom'>) => Promise<void>;
  onAddCustom: (name: string) => Promise<void>;
};

export function AddMeterForm({ pending, onAddReady, onAddCustom }: AddMeterFormProps) {
  const { t } = useTranslation();
  const { control, handleSubmit, reset, formState } = useForm<CustomMeterForm>({
    resolver: zodResolver(customMeterSchema),
    defaultValues: { name: '' },
  });

  const submitCustom = handleSubmit(async (values) => {
    await onAddCustom(values.name);
    reset({ name: '' });
  });

  const nameError = formState.errors.name ? t('meters.errors.invalidName') : undefined;

  return (
    <>
      {readyKinds.map((kind) => (
        <Button
          key={kind}
          label={t('meters.addKind', { name: t(meterKindKey(kind)) })}
          variant="secondary"
          disabled={pending}
          onPress={() => {
            void onAddReady(kind);
          }}
        />
      ))}
      <Controller
        control={control}
        name="name"
        render={({ field: { value, onChange, onBlur } }) => (
          <TextField
            label={t('meters.customName')}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            error={nameError}
            maxLength={200}
          />
        )}
      />
      <Button
        label={t('meters.addCustom')}
        disabled={pending}
        onPress={() => {
          void submitCustom();
        }}
      />
    </>
  );
}
