export { getApiBaseUrl } from '@/api/base-url';
export { queryClient } from '@/api/query-client';
export { apiFetch } from '@/api/mutator';
export * from '@/api/generated';

export const queryKeys = {
  stories: ['stories'] as const,
  story: (storyId: string) => ['stories', storyId] as const,
  apartments: ['apartments'] as const,
  apartment: (apartmentId: string) => ['apartments', apartmentId] as const,
  meters: (apartmentId: string) => ['apartments', apartmentId, 'meters'] as const,
  readings: (apartmentId: string, meterId: string) =>
    ['apartments', apartmentId, 'meters', meterId, 'readings'] as const,
  reading: (apartmentId: string, meterId: string, month: string) =>
    ['apartments', apartmentId, 'meters', meterId, 'readings', month] as const,
  tasks: (apartmentId: string, month: string) =>
    ['apartments', apartmentId, 'tasks', month] as const,
  payment: (apartmentId: string, month: string) =>
    ['apartments', apartmentId, 'payments', month] as const,
  documents: (apartmentId: string) => ['apartments', apartmentId, 'documents'] as const,
  object: (objectId: string) => ['objects', objectId] as const,
  invite: (code: string) => ['invites', code] as const,
  entitlement: ['entitlement'] as const,
  sessionUser: ['session', 'user'] as const,
  landlordBoard: (month: string) => ['landlord', 'apartments', month] as const,
};
