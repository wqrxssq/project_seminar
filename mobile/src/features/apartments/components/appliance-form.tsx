import { zodResolver } from '@hookform/resolvers/zod';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';

import type { Room } from '@/api/generated/models';
import { RoomPicker } from '@/features/apartments/components/room-picker';
import { applianceFormSchema, type ApplianceFormValues } from '@/features/apartments/schemas';
import { Button } from '@/shared/ui/button';
import { Text } from '@/shared/ui/text';
import { TextField } from '@/shared/ui/text-field';

type ApplianceFormProps = {
  rooms: Room[];
  nameLabel: string;
  roomHint: string;
  noneRoomLabel: string;
  roomChoiceLabel: (name: string) => string;
  submitLabel: string;
  defaultName?: string;
  defaultRoomId?: string | null;
  pending: boolean;
  onSubmit: (values: ApplianceFormValues) => Promise<void>;
  onCancel?: () => void;
  cancelLabel?: string;
};

export function ApplianceForm({
  rooms,
  nameLabel,
  roomHint,
  noneRoomLabel,
  roomChoiceLabel,
  submitLabel,
  defaultName = '',
  defaultRoomId = null,
  pending,
  onSubmit,
  onCancel,
  cancelLabel,
}: ApplianceFormProps) {
  const { t } = useTranslation();
  const { control, handleSubmit, reset, formState } = useForm<ApplianceFormValues>({
    resolver: zodResolver(applianceFormSchema),
    defaultValues: { name: defaultName, roomId: defaultRoomId },
  });

  const submit = handleSubmit(async (values) => {
    await onSubmit(values);
    reset({ name: defaultName, roomId: defaultRoomId });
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
      <Text>{roomHint}</Text>
      <Controller
        control={control}
        name="roomId"
        render={({ field: { value, onChange } }) => (
          <RoomPicker
            rooms={rooms}
            value={value}
            onChange={onChange}
            noneLabel={noneRoomLabel}
            roomLabel={roomChoiceLabel}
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
