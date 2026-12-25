import { zodResolver } from '@hookform/resolvers/zod';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';

import { ChoiceButton } from '@/features/apartments/components/choice-button';
import { documentFormSchema, type DocumentFormValues } from '@/features/documents/schemas';
import { Button } from '@/shared/ui/button';
import { Text } from '@/shared/ui/text';
import { TextField } from '@/shared/ui/text-field';

const documentTypes = ['contract', 'receipt', 'warranty', 'manual'] as const;
const visibilities = ['both_sides', 'own_side'] as const;

type DocumentFormProps = {
  pending: boolean;
  onSubmit: (values: DocumentFormValues) => Promise<void>;
};

export function DocumentForm({ pending, onSubmit }: DocumentFormProps) {
  const { t } = useTranslation();
  const { control, handleSubmit, reset, formState } = useForm<DocumentFormValues>({
    resolver: zodResolver(documentFormSchema),
    defaultValues: {
      title: '',
      type: 'warranty',
      visibility: 'both_sides',
      expiresOn: '',
    },
  });

  const submit = handleSubmit(async (values) => {
    try {
      await onSubmit(values);
      reset({
        title: '',
        type: 'warranty',
        visibility: 'both_sides',
        expiresOn: '',
      });
    } catch {
      // The screen already shows the save error; keep the typed values.
    }
  });

  const titleError = formState.errors.title ? t('documents.errors.invalidTitle') : undefined;
  const dateError = formState.errors.expiresOn ? t('documents.errors.invalidDate') : undefined;

  return (
    <>
      <Controller
        control={control}
        name="title"
        render={({ field: { value, onChange, onBlur } }) => (
          <TextField
            label={t('documents.titleLabel')}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            error={titleError}
            maxLength={200}
          />
        )}
      />
      <Text>{t('documents.typeHint')}</Text>
      <Controller
        control={control}
        name="type"
        render={({ field: { value, onChange } }) => (
          <>
            {documentTypes.map((type) => (
              <ChoiceButton
                key={type}
                label={t(`documents.types.${type}`)}
                selected={value === type}
                onPress={() => {
                  onChange(type);
                }}
              />
            ))}
          </>
        )}
      />
      <Text>{t('documents.visibilityHint')}</Text>
      <Controller
        control={control}
        name="visibility"
        render={({ field: { value, onChange } }) => (
          <>
            {visibilities.map((visibility) => (
              <ChoiceButton
                key={visibility}
                label={
                  visibility === 'both_sides' ? t('documents.bothSides') : t('documents.ownSide')
                }
                selected={value === visibility}
                onPress={() => {
                  onChange(visibility);
                }}
              />
            ))}
          </>
        )}
      />
      <Text>{t('documents.expiresOptional')}</Text>
      <Controller
        control={control}
        name="expiresOn"
        render={({ field: { value, onChange, onBlur } }) => (
          <TextField
            label={t('documents.expiresOn')}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            error={dateError}
            placeholder={t('documents.expiresPlaceholder')}
          />
        )}
      />
      <Button
        label={t('documents.save')}
        disabled={pending}
        onPress={() => {
          void submit();
        }}
      />
    </>
  );
}
