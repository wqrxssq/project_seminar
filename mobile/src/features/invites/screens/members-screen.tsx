import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useLocalSearchParams, useRouter } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Pressable, Share, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import type { ApartmentMembersItem, CreateInviteBodyKind, Invite } from '@/api/generated/models';
import {
  ApartmentsRequestError,
  fetchApartment,
  parseApartmentId,
} from '@/features/apartments/api';
import { apartmentRoleKey } from '@/features/apartments/role-label';
import {
  InvitesRequestError,
  closeApartmentTenantSide,
  createApartmentInvite,
  fetchEntitlement,
  formatInviteExpiry,
  removeApartmentMember,
  transferApartmentOwnership,
} from '@/features/invites/api';
import {
  callerIsOwner,
  callerMember,
  canCloseTenantSide,
  sameSideCoMembers,
  shortUserId,
} from '@/features/invites/membership';
import { currentUserId } from '@/features/invites/user-id';
import { minTouchTarget } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

type ConfirmAction =
  | { type: 'transfer'; userId: string; label: string }
  | { type: 'remove'; userId: string; label: string }
  | { type: 'close' };

function memberTitle(member: ApartmentMembersItem, roleLabel: string, ownerMark: string): string {
  const suffix = member.owner ? `, ${ownerMark}` : '';
  return `${roleLabel}${suffix}, ${shortUserId(member.user_id)}`;
}

export function MembersScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const queryClient = useQueryClient();
  const params = useLocalSearchParams<{ apartmentId?: string | string[] }>();
  const apartmentId = parseApartmentId(params.apartmentId);
  const [invite, setInvite] = useState<Invite | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [confirm, setConfirm] = useState<ConfirmAction | null>(null);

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
  const userQuery = useQuery({
    queryKey: queryKeys.sessionUser,
    queryFn: currentUserId,
  });
  const entitlementQuery = useQuery({
    queryKey: queryKeys.entitlement,
    queryFn: fetchEntitlement,
  });

  const refreshApartment = async () => {
    if (!apartmentId) {
      return;
    }
    await queryClient.invalidateQueries({ queryKey: queryKeys.apartment(apartmentId) });
    await queryClient.invalidateQueries({ queryKey: queryKeys.apartments });
  };

  const createInvite = useMutation({
    mutationFn: (kind: CreateInviteBodyKind) => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return createApartmentInvite(apartmentId, kind);
    },
  });
  const transfer = useMutation({
    mutationFn: (userId: string) => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return transferApartmentOwnership(apartmentId, userId);
    },
    onSuccess: refreshApartment,
  });
  const remove = useMutation({
    mutationFn: (userId: string) => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return removeApartmentMember(apartmentId, userId);
    },
    onSuccess: refreshApartment,
  });
  const closeTenants = useMutation({
    mutationFn: () => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return closeApartmentTenantSide(apartmentId);
    },
    onSuccess: refreshApartment,
  });

  const apartment = apartmentQuery.data;
  const userId = userQuery.data ?? null;
  const me = apartment ? callerMember(apartment, userId) : undefined;
  const isOwner = apartment ? callerIsOwner(apartment, userId) : false;
  const coMembers = apartment ? sameSideCoMembers(apartment, userId) : [];
  const showClose = apartment ? canCloseTenantSide(apartment, userId) : false;
  const notFound =
    apartmentId === null ||
    (apartmentQuery.error instanceof ApartmentsRequestError &&
      (apartmentQuery.error.status === 404 || apartmentQuery.error.status === 403));
  const busy =
    createInvite.isPending || transfer.isPending || remove.isPending || closeTenants.isPending;

  const create = async (kind: CreateInviteBodyKind) => {
    setActionError(null);
    setInvite(null);
    try {
      const created = await createInvite.mutateAsync(kind);
      setInvite(created);
    } catch (error) {
      if (error instanceof InvitesRequestError && error.code === 'premium_required') {
        setActionError(t('invites.errors.premiumRequired'));
        return;
      }
      setActionError(t('invites.errors.create'));
    }
  };

  const runConfirm = async () => {
    if (!confirm) {
      return;
    }
    setActionError(null);
    try {
      if (confirm.type === 'transfer') {
        await transfer.mutateAsync(confirm.userId);
      } else if (confirm.type === 'remove') {
        await remove.mutateAsync(confirm.userId);
      } else {
        await closeTenants.mutateAsync();
      }
      setConfirm(null);
    } catch {
      setActionError(
        confirm.type === 'transfer'
          ? t('invites.errors.transfer')
          : confirm.type === 'remove'
            ? t('invites.errors.remove')
            : t('invites.errors.close'),
      );
    }
  };

  const shareUrl = async () => {
    if (!invite) {
      return;
    }
    try {
      await Share.share({ message: invite.url });
    } catch {
      setActionError(t('invites.errors.share'));
    }
  };

  return (
    <Screen>
      {apartmentId ? (
        <Link href={`/apartments/${apartmentId}`} asChild>
          <Pressable
            accessibilityRole="link"
            accessibilityLabel={t('invites.backToPassport')}
            style={styles.link}
          >
            <Text variant="link">{t('invites.backToPassport')}</Text>
          </Pressable>
        </Link>
      ) : null}
      {apartmentId !== null && apartmentQuery.isPending ? (
        <Text>{t('invites.loading')}</Text>
      ) : null}
      {notFound ? <Text accessibilityRole="alert">{t('invites.errors.notFound')}</Text> : null}
      {apartmentQuery.isError && !notFound ? (
        <>
          <Text accessibilityRole="alert">{t('invites.errors.load')}</Text>
          <Button
            label={t('invites.retry')}
            onPress={() => {
              void apartmentQuery.refetch();
            }}
          />
        </>
      ) : null}
      {apartment ? (
        <>
          <Text variant="title" accessibilityRole="header">
            {t('invites.title')}
          </Text>
          {entitlementQuery.data ? (
            <Text>
              {entitlementQuery.data.plan === 'premium'
                ? t('invites.planPremium')
                : t('invites.planBase')}
            </Text>
          ) : null}
          {(apartment.members ?? []).map((member) => {
            const title = memberTitle(
              member,
              t(apartmentRoleKey(member.role)),
              t('invites.ownerMark'),
            );
            return (
              <Card key={member.user_id}>
                <Text>{title}</Text>
                {isOwner && member.user_id !== me?.user_id ? (
                  member.role === apartment.role ? (
                    <>
                      <Button
                        label={t('invites.transfer', { name: title })}
                        variant="secondary"
                        disabled={busy}
                        onPress={() => {
                          setActionError(null);
                          setConfirm({ type: 'transfer', userId: member.user_id, label: title });
                        }}
                      />
                      <Button
                        label={t('invites.remove', { name: title })}
                        variant="secondary"
                        disabled={busy}
                        onPress={() => {
                          setActionError(null);
                          setConfirm({ type: 'remove', userId: member.user_id, label: title });
                        }}
                      />
                    </>
                  ) : null
                ) : null}
              </Card>
            );
          })}
          {coMembers.length === 0 && isOwner ? <Text>{t('invites.aloneOnSide')}</Text> : null}

          <Button
            label={t('invites.createCounterparty')}
            disabled={busy}
            onPress={() => {
              void create('counterparty');
            }}
          />
          <Button
            label={t('invites.createSameSide')}
            variant="secondary"
            disabled={busy}
            onPress={() => {
              void create('same_side');
            }}
          />
          {invite ? (
            <Card>
              <Text>{t('invites.linkReady')}</Text>
              <Text selectable>{invite.url}</Text>
              <Text>{t('invites.expiresAt', { date: formatInviteExpiry(invite.expires_at) })}</Text>
              <Button
                label={t('invites.share')}
                onPress={() => {
                  void shareUrl();
                }}
              />
              <Button
                label={t('invites.openInvite')}
                variant="secondary"
                onPress={() => {
                  router.push(`/invites/${invite.code}`);
                }}
              />
            </Card>
          ) : null}

          {showClose ? (
            <Button
              label={t('invites.closeTenantSide')}
              variant="secondary"
              disabled={busy}
              onPress={() => {
                setActionError(null);
                setConfirm({ type: 'close' });
              }}
            />
          ) : null}

          {confirm ? (
            <Card>
              <Text>
                {confirm.type === 'close'
                  ? t('invites.confirmClose')
                  : confirm.type === 'transfer'
                    ? t('invites.confirmTransfer', { name: confirm.label })
                    : t('invites.confirmRemove', { name: confirm.label })}
              </Text>
              <Button
                label={t('invites.confirm')}
                disabled={busy}
                onPress={() => {
                  void runConfirm();
                }}
              />
              <Button
                label={t('invites.cancel')}
                variant="secondary"
                disabled={busy}
                onPress={() => {
                  setConfirm(null);
                }}
              />
            </Card>
          ) : null}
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
