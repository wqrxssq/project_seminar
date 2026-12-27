import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Redirect, useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';

import { queryKeys } from '@/api/client';
import { apartmentRoleKey } from '@/features/apartments/role-label';
import {
  InvitesRequestError,
  acceptApartmentInvite,
  fetchInvitePreview,
  formatInviteExpiry,
  parseInviteCode,
} from '@/features/invites/api';
import { setPendingInvite } from '@/features/invites/pending-invite';
import { Button } from '@/shared/ui/button';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';
import { useSessionStore } from '@/stores/session-store';

function previewErrorKey(
  error: unknown,
): 'invites.errors.expired' | 'invites.errors.missing' | 'invites.errors.loadPreview' {
  if (error instanceof InvitesRequestError) {
    if (error.status === 410 || error.code === 'invite_expired') {
      return 'invites.errors.expired';
    }
    if (error.status === 404) {
      return 'invites.errors.missing';
    }
  }
  return 'invites.errors.loadPreview';
}

function acceptErrorKey(
  error: unknown,
):
  | 'invites.errors.expired'
  | 'invites.errors.missing'
  | 'invites.errors.otherSide'
  | 'invites.errors.premiumRequired'
  | 'invites.errors.accept' {
  if (error instanceof InvitesRequestError) {
    if (error.status === 410 || error.code === 'invite_expired') {
      return 'invites.errors.expired';
    }
    if (error.status === 404) {
      return 'invites.errors.missing';
    }
    if (error.status === 409) {
      return 'invites.errors.otherSide';
    }
    if (error.code === 'premium_required') {
      return 'invites.errors.premiumRequired';
    }
  }
  return 'invites.errors.accept';
}

export function InviteScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const queryClient = useQueryClient();
  const status = useSessionStore((state) => state.status);
  const params = useLocalSearchParams<{ code?: string | string[] }>();
  const code = parseInviteCode(params.code);
  const [actionError, setActionError] = useState<string | null>(null);

  const preview = useQuery({
    queryKey: queryKeys.invite(code ?? ''),
    queryFn: () => {
      if (!code) {
        throw new InvitesRequestError(404);
      }
      return fetchInvitePreview(code);
    },
    enabled: status === 'signedIn' && code !== null,
  });

  const accept = useMutation({
    mutationFn: () => {
      if (!code) {
        throw new InvitesRequestError(404);
      }
      return acceptApartmentInvite(code);
    },
  });

  if (status === 'unknown') {
    return (
      <Screen>
        <Text>{t('auth.loading')}</Text>
      </Screen>
    );
  }

  if (status === 'signedOut') {
    if (code) {
      setPendingInvite(code);
    }
    return <Redirect href="/sign-in" />;
  }

  const onAccept = async () => {
    setActionError(null);
    try {
      const result = await accept.mutateAsync();
      await queryClient.invalidateQueries({ queryKey: queryKeys.apartments });
      await queryClient.invalidateQueries({ queryKey: queryKeys.apartment(result.apartment_id) });
      router.replace(`/apartments/${result.apartment_id}`);
    } catch (error) {
      setActionError(t(acceptErrorKey(error)));
    }
  };

  return (
    <Screen>
      <Text variant="title" accessibilityRole="header">
        {t('invites.previewTitle')}
      </Text>
      {code === null ? <Text accessibilityRole="alert">{t('invites.errors.missing')}</Text> : null}
      {code !== null && preview.isPending ? <Text>{t('invites.loading')}</Text> : null}
      {preview.isError ? (
        <Text accessibilityRole="alert">{t(previewErrorKey(preview.error))}</Text>
      ) : null}
      {preview.data ? (
        <>
          <Text>{t('invites.previewApartment', { id: preview.data.apartment_id })}</Text>
          <Text>{t(apartmentRoleKey(preview.data.role))}</Text>
          <Text>
            {preview.data.kind === 'same_side'
              ? t('invites.kindSameSide')
              : t('invites.kindCounterparty')}
          </Text>
          <Text>
            {t('invites.expiresAt', { date: formatInviteExpiry(preview.data.expires_at) })}
          </Text>
          <Button
            label={t('invites.accept')}
            disabled={accept.isPending}
            onPress={() => {
              void onAccept();
            }}
          />
        </>
      ) : null}
      {actionError ? <Text accessibilityRole="alert">{actionError}</Text> : null}
    </Screen>
  );
}
