import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { useRouter } from 'expo-router';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { useState } from 'react';

import { requestCode } from '@/features/auth/api';
import { setPendingPhone } from '@/features/auth/pending-phone';
import { phoneSchema, type PhoneForm } from '@/features/auth/schemas';
import { Button } from '@/shared/ui/button';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';
import { TextField } from '@/shared/ui/text-field';

export function SignInScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const [formError, setFormError] = useState<string | null>(null);
  const { control, handleSubmit, formState } = useForm<PhoneForm>({
    resolver: zodResolver(phoneSchema),
    defaultValues: { phone: '' },
  });

  const mutation = useMutation({
    mutationFn: (phone: string) => requestCode(phone),
  });

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null);
    const result = await mutation.mutateAsync(values.phone);
    if (result === 'ok') {
      setPendingPhone(values.phone);
      router.push('/verify');
      return;
    }
    if (result === 'invalid') {
      setFormError(t('auth.errors.invalidPhone'));
      return;
    }
    if (result === 'network') {
      setFormError(t('auth.errors.network'));
      return;
    }
    setFormError(t('auth.errors.generic'));
  });

  const phoneError = formState.errors.phone ? t('auth.errors.invalidPhone') : undefined;

  return (
    <Screen>
      <Text variant="title" accessibilityRole="header">
        {t('auth.signInTitle')}
      </Text>
      <Text tone="muted">{t('auth.signInHint')}</Text>
      <Controller
        control={control}
        name="phone"
        render={({ field: { value, onChange, onBlur } }) => (
          <TextField
            label={t('auth.phoneLabel')}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            error={phoneError}
            placeholder={t('auth.phonePlaceholder')}
            keyboardType="phone-pad"
            autoComplete="tel"
          />
        )}
      />
      {formError ? <Text accessibilityRole="alert">{formError}</Text> : null}
      <Button
        label={t('auth.requestCode')}
        onPress={() => {
          void onSubmit();
        }}
        disabled={mutation.isPending}
      />
    </Screen>
  );
}
