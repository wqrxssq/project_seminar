import { fireEvent, renderRouter, screen, waitFor } from 'expo-router/testing-library';
import { Share } from 'react-native';

import { queryClient } from '@/api/query-client';
import { persistSession } from '@/api/session';
import Apartment from '@/app/apartments/[apartmentId]';
import Members from '@/app/apartments/[apartmentId]/members';
import Calendar from '@/app/apartments/[apartmentId]/calendar';
import Documents from '@/app/apartments/[apartmentId]/documents';
import Payment from '@/app/apartments/[apartmentId]/payments';
import MeterReading from '@/app/apartments/[apartmentId]/meters/[meterId]';
import Invite from '@/app/invites/[code]';
import Index from '@/app/index';
import RootLayout from '@/app/_layout';
import SignIn from '@/app/sign-in';
import Stories from '@/app/stories/index';
import Story from '@/app/stories/[storyId]';
import Verify from '@/app/verify';
import NotFound from '@/app/+not-found';
import { clearPendingPhone } from '@/features/auth/pending-phone';
import { clearPendingInvite } from '@/features/invites/pending-invite';
import { useSessionStore } from '@/stores/session-store';
import '@/shared/i18n';

const routes = {
  _layout: RootLayout,
  index: Index,
  'apartments/[apartmentId]': Apartment,
  'apartments/[apartmentId]/calendar': Calendar,
  'apartments/[apartmentId]/documents': Documents,
  'apartments/[apartmentId]/payments': Payment,
  'apartments/[apartmentId]/members': Members,
  'apartments/[apartmentId]/meters/[meterId]': MeterReading,
  'invites/[code]': Invite,
  'sign-in': SignIn,
  verify: Verify,
  'stories/index': Stories,
  'stories/[storyId]': Story,
  '+not-found': NotFound,
};

const apartmentId = '11111111-1111-4111-8111-111111111111';
const landlordId = '22222222-2222-4222-8222-222222222222';
const tenantId = '33333333-3333-4333-8333-333333333333';
const coLandlordId = '44444444-4444-4444-8444-444444444444';
const inviteCode = 'invite-code-1';
const inviteUrl = `kvartirnik://invites/${inviteCode}`;
const expiresAt = '2027-01-01T12:00:00Z';

type Member = {
  user_id: string;
  role: 'tenant' | 'landlord' | 'resident';
  owner: boolean;
};

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

function accessTokenFor(userId: string): string {
  const encode = (value: object) => Buffer.from(JSON.stringify(value)).toString('base64url');
  return `${encode({ alg: 'none' })}.${encode({ sub: userId })}.sig`;
}

function apartmentBody(role: Member['role'], members: Member[]) {
  return {
    id: apartmentId,
    role,
    status: 'active',
    rooms: [{ id: '55555555-5555-4555-8555-555555555555', name: 'Кухня' }],
    appliances: [],
    members,
  };
}

async function signInAs(userId: string) {
  await persistSession({ accessToken: accessTokenFor(userId), refreshToken: 'refresh-1' });
}

async function renderMembers() {
  await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}/members` });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

async function renderInvite() {
  await renderRouter(routes, { initialUrl: `/invites/${inviteCode}` });
  await waitFor(() => {
    expect(screen.queryByText('Загрузка')).not.toBeOnTheScreen();
  });
}

describe('invites members and owner', () => {
  const fetchMock = jest.fn<ReturnType<typeof fetch>, Parameters<typeof fetch>>();
  const landlordOwner: Member = { user_id: landlordId, role: 'landlord', owner: true };
  const tenantOwner: Member = { user_id: tenantId, role: 'tenant', owner: true };
  const coLandlord: Member = { user_id: coLandlordId, role: 'landlord', owner: false };

  beforeEach(() => {
    fetchMock.mockReset();
    globalThis.fetch = fetchMock as unknown as typeof fetch;
    queryClient.clear();
    queryClient.setDefaultOptions({ queries: { retry: false } });
    clearPendingPhone();
    clearPendingInvite();
    useSessionStore.getState().setStatus('unknown');
    jest.spyOn(Share, 'share').mockResolvedValue({
      action: Share.sharedAction,
      activityType: undefined,
    });
  });

  afterEach(() => {
    queryClient.setDefaultOptions({ queries: { retry: 1 } });
    jest.restoreAllMocks();
  });

  function mockApartmentWorld(options: {
    role: Member['role'];
    members: Member[];
    plan?: 'base' | 'premium';
    inviteStatus?: number;
    inviteBody?: unknown;
    previewStatus?: number;
    previewBody?: unknown;
    acceptStatus?: number;
    acceptBody?: unknown;
  }) {
    let members = options.members;
    fetchMock.mockImplementation(async (input, init) => {
      const url = String(input);
      const method = (init?.method ?? 'GET').toUpperCase();
      if (url.endsWith(`/v1/apartments/${apartmentId}`) && method === 'GET') {
        return jsonResponse(200, apartmentBody(options.role, members));
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/meters`) && method === 'GET') {
        return jsonResponse(200, { meters: [] });
      }
      if (url.endsWith('/v1/apartments') && method === 'GET') {
        return jsonResponse(200, { apartments: [apartmentBody(options.role, members)] });
      }
      if (url.endsWith('/v1/me/entitlement') && method === 'GET') {
        return jsonResponse(200, {
          plan: options.plan ?? 'base',
          apartment_limit: options.plan === 'premium' ? 5 : 1,
        });
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/invites`) && method === 'POST') {
        if (options.inviteStatus && options.inviteStatus !== 201) {
          return jsonResponse(options.inviteStatus, options.inviteBody);
        }
        const kind = JSON.parse(String(init?.body)).kind as string;
        return jsonResponse(201, {
          code: inviteCode,
          kind,
          expires_at: expiresAt,
          url: inviteUrl,
        });
      }
      if (url.endsWith(`/v1/invites/${inviteCode}`) && method === 'GET') {
        if (options.previewStatus && options.previewStatus !== 200) {
          return jsonResponse(options.previewStatus, options.previewBody);
        }
        return jsonResponse(
          200,
          options.previewBody ?? {
            apartment_id: apartmentId,
            role: 'tenant',
            kind: 'counterparty',
            expires_at: expiresAt,
          },
        );
      }
      if (url.endsWith(`/v1/invites/${inviteCode}/acceptance`) && method === 'POST') {
        if (options.acceptStatus && options.acceptStatus !== 200) {
          return jsonResponse(options.acceptStatus, options.acceptBody);
        }
        members = [landlordOwner, { user_id: tenantId, role: 'tenant', owner: true }];
        return jsonResponse(
          200,
          options.acceptBody ?? { apartment_id: apartmentId, role: 'tenant', owner: true },
        );
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/ownership`) && method === 'POST') {
        members = members.map((member) => ({
          ...member,
          owner: member.user_id === JSON.parse(String(init?.body)).user_id,
        }));
        return new Response(null, { status: 204 });
      }
      if (url.includes(`/v1/apartments/${apartmentId}/members/`) && method === 'DELETE') {
        const removed = url.split('/').pop();
        members = members.filter((member) => member.user_id !== removed);
        return new Response(null, { status: 204 });
      }
      if (url.endsWith(`/v1/apartments/${apartmentId}/tenant-side/closure`) && method === 'POST') {
        members = members.filter((member) => member.role !== 'tenant');
        return new Response(null, { status: 204 });
      }
      if (url.includes('/v1/auth/codes') && method === 'POST') {
        return new Response(null, { status: 202 });
      }
      if (url.includes('/v1/auth/sessions') && !url.includes('/refresh') && method === 'POST') {
        return jsonResponse(200, {
          access_token: accessTokenFor(tenantId),
          refresh_token: 'refresh-1',
          expires_in: 900,
        });
      }
      if (url.includes('/v1/me/devices') && method === 'PUT') {
        return new Response(null, { status: 204 });
      }
      return jsonResponse(404, { error: { code: 'not_found', message: 'missing' } });
    });
  }

  it('opens members from the passport and shows a counterparty invite url', async () => {
    await signInAs(landlordId);
    mockApartmentWorld({ role: 'landlord', members: [landlordOwner] });

    await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}` });
    await waitFor(() => {
      expect(screen.getByRole('link', { name: 'Участники и приглашения' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('link', { name: 'Участники и приглашения' }));
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Участники и приглашения' })).toBeOnTheScreen();
    });

    await fireEvent.press(screen.getByRole('button', { name: 'Пригласить другую роль' }));
    await waitFor(() => {
      expect(screen.getByText(inviteUrl)).toBeOnTheScreen();
    });
    expect(screen.getByRole('button', { name: 'Поделиться ссылкой' })).toBeOnTheScreen();
  });

  it('shows premium_required when a base plan invites the same side', async () => {
    await signInAs(landlordId);
    mockApartmentWorld({
      role: 'landlord',
      members: [landlordOwner],
      inviteStatus: 403,
      inviteBody: { error: { code: 'premium_required', message: 'premium required' } },
    });

    await renderMembers();
    await fireEvent.press(screen.getByRole('button', { name: 'Пригласить на свою сторону' }));
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(
        'На базовом тарифе нельзя пригласить второго человека той же роли. Нужен Premium.',
      );
    });
    expect(screen.queryByText(inviteUrl)).not.toBeOnTheScreen();
  });

  it('previews the apartment and role, then accepts the invite', async () => {
    await signInAs(tenantId);
    mockApartmentWorld({
      role: 'tenant',
      members: [landlordOwner, tenantOwner],
    });

    await renderInvite();
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Приглашение' })).toBeOnTheScreen();
    });
    expect(screen.getByText(`Квартира ${apartmentId}`)).toBeOnTheScreen();
    expect(screen.getByText('Наниматель')).toBeOnTheScreen();

    await fireEvent.press(screen.getByRole('button', { name: 'Принять приглашение' }));
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Паспорт квартиры' })).toBeOnTheScreen();
    });
    expect(screen.getByText('Наниматель')).toBeOnTheScreen();
  });

  it('does not grant a role when the invite is older than seven days', async () => {
    await signInAs(tenantId);
    mockApartmentWorld({
      role: 'tenant',
      members: [landlordOwner],
      previewStatus: 410,
      previewBody: { error: { code: 'invite_expired', message: 'invite expired' } },
    });

    await renderInvite();
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(
        'Ссылка старше 7 суток. Роль не выдана, состав квартиры прежний.',
      );
    });
    expect(screen.queryByRole('button', { name: 'Принять приглашение' })).not.toBeOnTheScreen();
  });

  it('keeps a tenant on the tenant side when they open a landlord invite', async () => {
    await signInAs(tenantId);
    mockApartmentWorld({
      role: 'tenant',
      members: [landlordOwner, tenantOwner],
      previewBody: {
        apartment_id: apartmentId,
        role: 'landlord',
        kind: 'counterparty',
        expires_at: expiresAt,
      },
      acceptStatus: 409,
      acceptBody: { error: { code: 'conflict', message: 'already a member of the other side' } },
    });

    await renderInvite();
    await waitFor(() => {
      expect(screen.getByText('Арендодатель')).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Принять приглашение' }));
    await waitFor(() => {
      expect(screen.getByRole('alert')).toHaveTextContent(
        'Вы уже на другой стороне этой квартиры. Роль не меняется.',
      );
    });
    expect(screen.queryByRole('header', { name: 'Паспорт квартиры' })).not.toBeOnTheScreen();
  });

  it('accepts the same invite twice without leaving the apartment', async () => {
    await signInAs(tenantId);
    mockApartmentWorld({
      role: 'tenant',
      members: [landlordOwner, tenantOwner],
    });

    await renderInvite();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Принять приглашение' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Принять приглашение' }));
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Паспорт квартиры' })).toBeOnTheScreen();
    });

    await renderInvite();
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Принять приглашение' })).toBeOnTheScreen();
    });
    await fireEvent.press(screen.getByRole('button', { name: 'Принять приглашение' }));
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Паспорт квартиры' })).toBeOnTheScreen();
    });
    const accepts = fetchMock.mock.calls.filter((call) =>
      String(call[0]).includes(`/v1/invites/${inviteCode}/acceptance`),
    );
    expect(accepts).toHaveLength(2);
  });

  it('lets an unsigned user sign in and continue the invite', async () => {
    mockApartmentWorld({
      role: 'tenant',
      members: [landlordOwner, tenantOwner],
    });

    await renderRouter(routes, { initialUrl: `/invites/${inviteCode}` });
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    });

    await fireEvent.changeText(screen.getByLabelText('Номер телефона'), '+79991234567');
    await fireEvent.press(screen.getByRole('button', { name: 'Получить код' }));
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Код из SMS' })).toBeOnTheScreen();
    });
    await fireEvent.changeText(screen.getByLabelText('Код'), '123456');
    await fireEvent.press(screen.getByRole('button', { name: 'Войти' }));

    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Приглашение' })).toBeOnTheScreen();
    });
    await waitFor(() => {
      expect(screen.getByText('Наниматель')).toBeOnTheScreen();
    });
  });

  it('lets the landlord owner transfer, remove, and close the tenant side', async () => {
    await signInAs(landlordId);
    mockApartmentWorld({
      role: 'landlord',
      members: [landlordOwner, coLandlord, tenantOwner],
      plan: 'premium',
    });

    await renderMembers();
    const coTitle = `Арендодатель, ${coLandlordId.slice(-4)}`;
    expect(screen.getByRole('button', { name: `Передать owner: ${coTitle}` })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: `Закрыть доступ: ${coTitle}` })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Закрыть сторону нанимателя' })).toBeOnTheScreen();

    await fireEvent.press(screen.getByRole('button', { name: `Передать owner: ${coTitle}` }));
    await fireEvent.press(screen.getByRole('button', { name: 'Подтвердить' }));
    await waitFor(() => {
      expect(
        screen.queryByRole('button', { name: 'Закрыть сторону нанимателя' }),
      ).not.toBeOnTheScreen();
    });
  });

  it('hides owner actions from a same-side co-member', async () => {
    await signInAs(coLandlordId);
    mockApartmentWorld({
      role: 'landlord',
      members: [landlordOwner, coLandlord, tenantOwner],
      plan: 'premium',
    });

    await renderMembers();
    expect(screen.queryByRole('button', { name: /Передать owner/ })).not.toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: /Закрыть доступ/ })).not.toBeOnTheScreen();
    expect(
      screen.queryByRole('button', { name: 'Закрыть сторону нанимателя' }),
    ).not.toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Пригласить другую роль' })).toBeOnTheScreen();
  });

  it('lets the owner remove a co-member after confirmation', async () => {
    await signInAs(landlordId);
    mockApartmentWorld({
      role: 'landlord',
      members: [landlordOwner, coLandlord],
      plan: 'premium',
    });

    await renderMembers();
    const coTitle = `Арендодатель, ${coLandlordId.slice(-4)}`;
    await fireEvent.press(screen.getByRole('button', { name: `Закрыть доступ: ${coTitle}` }));
    await fireEvent.press(screen.getByRole('button', { name: 'Подтвердить' }));
    await waitFor(() => {
      expect(screen.queryByText(coTitle)).not.toBeOnTheScreen();
    });
  });

  it('lets the landlord owner close the tenant side after confirmation', async () => {
    await signInAs(landlordId);
    mockApartmentWorld({
      role: 'landlord',
      members: [landlordOwner, tenantOwner],
    });

    await renderMembers();
    await fireEvent.press(screen.getByRole('button', { name: 'Закрыть сторону нанимателя' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Подтвердить' }));
    await waitFor(() => {
      expect(screen.queryByText(`Наниматель, owner, ${tenantId.slice(-4)}`)).not.toBeOnTheScreen();
    });
    expect(
      screen.queryByRole('button', { name: 'Закрыть сторону нанимателя' }),
    ).not.toBeOnTheScreen();
  });

  it('sends unsigned users from members to sign-in', async () => {
    await renderRouter(routes, { initialUrl: `/apartments/${apartmentId}/members` });
    await waitFor(() => {
      expect(screen.getByRole('header', { name: 'Вход' })).toBeOnTheScreen();
    });
  });
});
