import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation } from '@tanstack/react-query';
import { Redirect, useRouter } from 'expo-router';
import { Controller, useForm } from 'react-hook-form';
import { useTranslation } from 'react-i18next';
import { useState } from 'react';

import { requestCode, signInWithCode } from '@/features/auth/api';
import { clearPendingPhone, getPendingPhone } from '@/features/auth/pending-phone';
import { takePendingInvite } from '@/features/invites/pending-invite';
import { codeSchema, type CodeForm } from '@/features/auth/schemas';
import { Button } from '@/shared/ui/button';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';
import { TextField } from '@/shared/ui/text-field';

export function VerifyScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const phone = getPendingPhone();
  const [formError, setFormError] = useState<string | null>(null);
  const { control, handleSubmit, formState } = useForm<CodeForm>({
    resolver: zodResolver(codeSchema),
    defaultValues: { code: '' },
  });

  const signInMutation = useMutation({
    mutationFn: (code: string) => signInWithCode(phone ?? '', code),
  });
  const resendMutation = useMutation({
    mutationFn: () => requestCode(phone ?? ''),
  });

  if (!phone) {
    return <Redirect href="/sign-in" />;
  }

  const onSubmit = handleSubmit(async (values) => {
    setFormError(null);
    const result = await signInMutation.mutateAsync(values.code);
    if (result === 'ok') {
      const invite = takePendingInvite();
      router.replace(invite ? `/invites/${invite}` : '/');
      return;
    }
    if (result === 'wrong') {
      setFormError(t('auth.errors.wrongCode'));
      return;
    }
    if (result === 'invalid') {
      setFormError(t('auth.errors.invalidCode'));
      return;
    }
    if (result === 'network') {
      setFormError(t('auth.errors.network'));
      return;
    }
    setFormError(t('auth.errors.generic'));
  });

  const onResend = async () => {
    setFormError(null);
    const result = await resendMutation.mutateAsync();
    if (result === 'ok') {
      return;
    }
    if (result === 'network') {
      setFormError(t('auth.errors.network'));
      return;
    }
    setFormError(t('auth.errors.generic'));
  };

  const codeError = formState.errors.code ? t('auth.errors.invalidCode') : undefined;

  return (
    <Screen>
      <Text variant="title" accessibilityRole="header">
        {t('auth.verifyTitle')}
      </Text>
      <Text tone="muted">{t('auth.verifyHint')}</Text>
      <Controller
        control={control}
        name="code"
        render={({ field: { value, onChange, onBlur } }) => (
          <TextField
            label={t('auth.codeLabel')}
            value={value}
            onChangeText={onChange}
            onBlur={onBlur}
            error={codeError}
            placeholder={t('auth.codePlaceholder')}
            keyboardType="number-pad"
            autoComplete="one-time-code"
            maxLength={6}
          />
        )}
      />
      {formError ? <Text accessibilityRole="alert">{formError}</Text> : null}
      <Button
        label={t('auth.submitCode')}
        onPress={() => {
          void onSubmit();
        }}
        disabled={signInMutation.isPending}
      />
      <Button
        variant="secondary"
        label={t('auth.resendCode')}
        onPress={() => {
          void onResend();
        }}
        disabled={resendMutation.isPending}
      />
      <Button
        variant="secondary"
        label={t('auth.changePhone')}
        onPress={() => {
          clearPendingPhone();
          router.replace('/sign-in');
        }}
      />
    </Screen>
  );
}
