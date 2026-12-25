import { useQuery } from '@tanstack/react-query';
import { Link, useRouter } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import { fetchStories } from '@/features/stories/api';
import { minTouchTarget } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

export function StoriesScreen() {
  const { t } = useTranslation();
  const router = useRouter();
  const query = useQuery({
    queryKey: queryKeys.stories,
    queryFn: fetchStories,
  });

  return (
    <Screen>
      <Link href="/" asChild>
        <Pressable
          accessibilityRole="link"
          accessibilityLabel={t('stories.backHome')}
          style={styles.link}
        >
          <Text variant="link">{t('stories.backHome')}</Text>
        </Pressable>
      </Link>
      <Text variant="title" accessibilityRole="header">
        {t('stories.title')}
      </Text>
      {query.isPending ? <Text>{t('stories.loading')}</Text> : null}
      {query.isError ? (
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
      {query.data?.map((story) => (
        <Pressable
          key={story.id}
          accessibilityRole="button"
          accessibilityLabel={story.title}
          onPress={() => {
            router.push({ pathname: '/stories/[storyId]', params: { storyId: story.id } });
          }}
          style={styles.cardPress}
        >
          <Card>
            <Text>{story.title}</Text>
          </Card>
        </Pressable>
      ))}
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
  cardPress: {
    minHeight: minTouchTarget,
  },
});
