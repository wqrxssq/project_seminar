import { useQuery } from '@tanstack/react-query';
import { Link, useLocalSearchParams } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import { fetchStory, parseStoryId, StoriesRequestError } from '@/features/stories/api';
import { minTouchTarget } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

export function StoryScreen() {
  const { t } = useTranslation();
  const params = useLocalSearchParams<{ storyId?: string | string[] }>();
  const storyId = parseStoryId(params.storyId);
  const query = useQuery({
    queryKey: queryKeys.story(storyId ?? ''),
    queryFn: () => {
      if (!storyId) {
        throw new StoriesRequestError(404);
      }
      return fetchStory(storyId);
    },
    enabled: storyId !== null,
  });

  const notFound =
    storyId === null || (query.error instanceof StoriesRequestError && query.error.status === 404);

  return (
    <Screen>
      <Link href="/stories" asChild>
        <Pressable
          accessibilityRole="link"
          accessibilityLabel={t('stories.backToList')}
          style={styles.link}
        >
          <Text variant="link">{t('stories.backToList')}</Text>
        </Pressable>
      </Link>
      {storyId !== null && query.isPending ? <Text>{t('stories.loading')}</Text> : null}
      {notFound ? <Text accessibilityRole="alert">{t('stories.errors.notFound')}</Text> : null}
      {query.isError && !notFound ? (
        <>
          <Text accessibilityRole="alert">{t('stories.errors.load')}</Text>
          <Button
            label={t('stories.retry')}
            onPress={() => {
              void query.refetch();
            }}
          />
        </>
      ) : null}
      {query.data ? (
        <>
          <Text variant="title" accessibilityRole="header">
            {query.data.title}
          </Text>
          <Text>{query.data.body}</Text>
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
