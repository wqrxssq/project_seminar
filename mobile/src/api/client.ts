export { getApiBaseUrl } from '@/api/base-url';
export { queryClient } from '@/api/query-client';
export { apiFetch } from '@/api/mutator';
export * from '@/api/generated';

export const queryKeys = {
  stories: ['stories'] as const,
  story: (storyId: string) => ['stories', storyId] as const,
  apartments: ['apartments'] as const,
  apartment: (apartmentId: string) => ['apartments', apartmentId] as const,
};
