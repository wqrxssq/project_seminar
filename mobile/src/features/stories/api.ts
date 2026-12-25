import { getStory, listStories } from '@/api/generated';
import { StoryId, type Story } from '@/api/generated/models';

export class StoriesRequestError extends Error {
  readonly status: number;

  constructor(status: number) {
    super(`stories request failed: ${status}`);
    this.name = 'StoriesRequestError';
    this.status = status;
  }
}

const storyIds = new Set<string>(Object.values(StoryId));

function isStoryId(value: string): value is StoryId {
  return storyIds.has(value);
}

export function parseStoryId(value: string | string[] | undefined): StoryId | null {
  const raw = Array.isArray(value) ? value[0] : value;
  if (typeof raw !== 'string' || !isStoryId(raw)) {
    return null;
  }
  return raw;
}

export async function fetchStories(): Promise<Story[]> {
  const result = await listStories();
  if (result.status !== 200) {
    throw new StoriesRequestError(result.status);
  }
  return result.data.stories;
}

export async function fetchStory(storyId: StoryId): Promise<Story> {
  const result = await getStory(storyId);
  if (result.status !== 200) {
    throw new StoriesRequestError(result.status);
  }
  return result.data;
}
