import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import type { Appliance, Room } from '@/api/generated/models';
import {
  ApartmentsRequestError,
  addAppliance,
  addRoom,
  editAppliance,
  fetchApartment,
  parseApartmentId,
  renameRoom,
  replaceApartmentAppliance,
} from '@/features/apartments/api';
import { ApplianceForm } from '@/features/apartments/components/appliance-form';
import { NameForm } from '@/features/apartments/components/name-form';
import { apartmentOwnerKey, apartmentRoleKey } from '@/features/apartments/role-label';
import type { ApplianceFormValues } from '@/features/apartments/schemas';
import { callerIsOwner } from '@/features/invites/membership';
import { currentUserId } from '@/features/invites/user-id';
import { MetersSection } from '@/features/meters/components/meters-section';
import { minTouchTarget } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

function roomNameOf(rooms: Room[], roomId: string | null | undefined): string | undefined {
  if (!roomId) {
    return undefined;
  }
  return rooms.find((room) => room.id === roomId)?.name;
}

export function ApartmentScreen() {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const params = useLocalSearchParams<{ apartmentId?: string | string[] }>();
  const apartmentId = parseApartmentId(params.apartmentId);
  const [renamingRoomId, setRenamingRoomId] = useState<string | null>(null);
  const [editingApplianceId, setEditingApplianceId] = useState<string | null>(null);
  const [replacingApplianceId, setReplacingApplianceId] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);

  const query = useQuery({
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

  const refreshPassport = async () => {
    if (!apartmentId) {
      return;
    }
    await queryClient.invalidateQueries({ queryKey: queryKeys.apartment(apartmentId) });
  };

  const createRoom = useMutation({
    mutationFn: (name: string) => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return addRoom(apartmentId, name);
    },
    onSuccess: refreshPassport,
  });
  const updateRoomName = useMutation({
    mutationFn: ({ roomId, name }: { roomId: string; name: string }) => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return renameRoom(apartmentId, roomId, name);
    },
    onSuccess: refreshPassport,
  });
  const createAppliance = useMutation({
    mutationFn: (values: ApplianceFormValues) => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return addAppliance(apartmentId, values.name, values.roomId);
    },
    onSuccess: refreshPassport,
  });
  const patchAppliance = useMutation({
    mutationFn: ({ applianceId, values }: { applianceId: string; values: ApplianceFormValues }) => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return editAppliance(apartmentId, applianceId, values.name, values.roomId);
    },
    onSuccess: refreshPassport,
  });
  const replaceAppliance = useMutation({
    mutationFn: ({ applianceId, values }: { applianceId: string; values: ApplianceFormValues }) => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return replaceApartmentAppliance(apartmentId, applianceId, values.name, values.roomId);
    },
    onSuccess: refreshPassport,
  });

  const notFound =
    apartmentId === null ||
    (query.error instanceof ApartmentsRequestError &&
      (query.error.status === 404 || query.error.status === 403));
  const rooms = query.data?.rooms ?? [];
  const appliances = query.data?.appliances ?? [];
  const isOwner = query.data ? callerIsOwner(query.data, userQuery.data ?? null) : false;
  const busy =
    createRoom.isPending ||
    updateRoomName.isPending ||
    createAppliance.isPending ||
    patchAppliance.isPending ||
    replaceAppliance.isPending;

  const runAction = async (
    action: () => Promise<unknown>,
    errorKey: 'saveRoom' | 'saveAppliance',
  ) => {
    setActionError(null);
    try {
      await action();
    } catch (error) {
      setActionError(
        errorKey === 'saveRoom'
          ? t('apartments.errors.saveRoom')
          : t('apartments.errors.saveAppliance'),
      );
      throw error;
    }
  };

  return (
    <Screen>
      <Link href="/" asChild>
        <Pressable
          accessibilityRole="link"
          accessibilityLabel={t('apartments.backToList')}
          style={styles.link}
        >
          <Text variant="link">{t('apartments.backToList')}</Text>
        </Pressable>
      </Link>
      {apartmentId !== null && query.isPending ? <Text>{t('apartments.loading')}</Text> : null}
      {notFound ? <Text accessibilityRole="alert">{t('apartments.errors.notFound')}</Text> : null}
      {query.isError && !notFound ? (
        <>
          <Text accessibilityRole="alert">{t('apartments.errors.loadOne')}</Text>
          <Button
            label={t('apartments.retry')}
            onPress={() => {
              void query.refetch();
            }}
          />
        </>
      ) : null}
      {query.data ? (
        <>
          <Text variant="title" accessibilityRole="header">
            {t('apartments.passportTitle')}
          </Text>
          <Text>{t(apartmentRoleKey(query.data.role))}</Text>
          {isOwner ? <Text>{t(apartmentOwnerKey(query.data.role))}</Text> : null}
          {apartmentId ? (
            <Link href={`/apartments/${apartmentId}/calendar`} asChild>
              <Pressable
                accessibilityRole="link"
                accessibilityLabel={t('apartments.openCalendar')}
                style={styles.link}
              >
                <Text variant="link">{t('apartments.openCalendar')}</Text>
              </Pressable>
            </Link>
          ) : null}
          {apartmentId ? (
            <Link href={`/apartments/${apartmentId}/documents`} asChild>
              <Pressable
                accessibilityRole="link"
                accessibilityLabel={t('apartments.openDocuments')}
                style={styles.link}
              >
                <Text variant="link">{t('apartments.openDocuments')}</Text>
              </Pressable>
            </Link>
          ) : null}
          {apartmentId ? (
            <Link href={`/apartments/${apartmentId}/members`} asChild>
              <Pressable
                accessibilityRole="link"
                accessibilityLabel={t('apartments.openMembers')}
                style={styles.link}
              >
                <Text variant="link">{t('apartments.openMembers')}</Text>
              </Pressable>
            </Link>
          ) : null}

          <Text variant="title" accessibilityRole="header">
            {t('apartments.roomsTitle')}
          </Text>
          {rooms.length === 0 ? <Text>{t('apartments.emptyRooms')}</Text> : null}
          {rooms.map((room) => (
            <Card key={room.id}>
              <Text>{room.name}</Text>
              {renamingRoomId === room.id ? (
                <NameForm
                  nameLabel={t('apartments.renameRoomName')}
                  submitLabel={t('apartments.saveRoomName')}
                  defaultName={room.name}
                  pending={busy}
                  cancelLabel={t('apartments.cancel')}
                  onCancel={() => {
                    setRenamingRoomId(null);
                  }}
                  onSubmit={async (name) => {
                    await runAction(async () => {
                      await updateRoomName.mutateAsync({ roomId: room.id, name });
                      setRenamingRoomId(null);
                    }, 'saveRoom');
                  }}
                />
              ) : (
                <Button
                  label={t('apartments.renameRoom', { name: room.name })}
                  variant="secondary"
                  disabled={busy}
                  onPress={() => {
                    setActionError(null);
                    setRenamingRoomId(room.id);
                    setEditingApplianceId(null);
                    setReplacingApplianceId(null);
                  }}
                />
              )}
            </Card>
          ))}
          <NameForm
            nameLabel={t('apartments.roomName')}
            submitLabel={t('apartments.addRoom')}
            pending={busy}
            onSubmit={async (name) => {
              await runAction(() => createRoom.mutateAsync(name), 'saveRoom');
            }}
          />

          <Text variant="title" accessibilityRole="header">
            {t('apartments.appliancesTitle')}
          </Text>
          {appliances.length === 0 ? <Text>{t('apartments.emptyAppliances')}</Text> : null}
          {appliances.map((appliance: Appliance) => {
            const boundRoom = roomNameOf(rooms, appliance.room_id);
            const placement = boundRoom
              ? t('apartments.applianceInRoom', { name: appliance.name, room: boundRoom })
              : t('apartments.applianceOnApartment', { name: appliance.name });
            return (
              <Card key={appliance.id}>
                <Text>{placement}</Text>
                {editingApplianceId === appliance.id ? (
                  <>
                    <Text>{t('apartments.editHint')}</Text>
                    <ApplianceForm
                      rooms={rooms}
                      nameLabel={t('apartments.editApplianceName')}
                      roomHint={t('apartments.applianceRoom')}
                      noneRoomLabel={t('apartments.editNoRoom')}
                      roomChoiceLabel={(name) => t('apartments.editRoomChoice', { name })}
                      submitLabel={t('apartments.saveApplianceEdit')}
                      defaultName={appliance.name}
                      defaultRoomId={appliance.room_id ?? null}
                      pending={busy}
                      cancelLabel={t('apartments.cancel')}
                      onCancel={() => {
                        setEditingApplianceId(null);
                      }}
                      onSubmit={async (values) => {
                        await runAction(async () => {
                          await patchAppliance.mutateAsync({
                            applianceId: appliance.id,
                            values,
                          });
                          setEditingApplianceId(null);
                        }, 'saveAppliance');
                      }}
                    />
                  </>
                ) : null}
                {replacingApplianceId === appliance.id ? (
                  <>
                    <Text>{t('apartments.replaceHint')}</Text>
                    <ApplianceForm
                      rooms={rooms}
                      nameLabel={t('apartments.replaceApplianceName')}
                      roomHint={t('apartments.applianceRoom')}
                      noneRoomLabel={t('apartments.replaceNoRoom')}
                      roomChoiceLabel={(name) => t('apartments.replaceRoomChoice', { name })}
                      submitLabel={t('apartments.confirmReplace')}
                      defaultName={appliance.name}
                      defaultRoomId={appliance.room_id ?? null}
                      pending={busy}
                      cancelLabel={t('apartments.cancel')}
                      onCancel={() => {
                        setReplacingApplianceId(null);
                      }}
                      onSubmit={async (values) => {
                        await runAction(async () => {
                          await replaceAppliance.mutateAsync({
                            applianceId: appliance.id,
                            values,
                          });
                          setReplacingApplianceId(null);
                        }, 'saveAppliance');
                      }}
                    />
                  </>
                ) : null}
                {editingApplianceId !== appliance.id && replacingApplianceId !== appliance.id ? (
                  <>
                    <Button
                      label={t('apartments.editAppliance', { name: appliance.name })}
                      variant="secondary"
                      disabled={busy}
                      onPress={() => {
                        setActionError(null);
                        setEditingApplianceId(appliance.id);
                        setReplacingApplianceId(null);
                        setRenamingRoomId(null);
                      }}
                    />
                    <Button
                      label={t('apartments.replaceAppliance', { name: appliance.name })}
                      variant="secondary"
                      disabled={busy}
                      onPress={() => {
                        setActionError(null);
                        setReplacingApplianceId(appliance.id);
                        setEditingApplianceId(null);
                        setRenamingRoomId(null);
                      }}
                    />
                  </>
                ) : null}
              </Card>
            );
          })}
          <ApplianceForm
            rooms={rooms}
            nameLabel={t('apartments.applianceName')}
            roomHint={t('apartments.applianceRoom')}
            noneRoomLabel={t('apartments.noRoom')}
            roomChoiceLabel={(name) => t('apartments.roomChoice', { name })}
            submitLabel={t('apartments.addAppliance')}
            pending={busy}
            onSubmit={async (values) => {
              await runAction(() => createAppliance.mutateAsync(values), 'saveAppliance');
            }}
          />
          {apartmentId ? <MetersSection apartmentId={apartmentId} /> : null}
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
