import { useMutation } from '@tanstack/react-query';
import { Link } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { signOut } from '@/features/auth/api';
import { colors, minTouchTarget, radius, spacing } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

export function HomeScreen() {
  const { t } = useTranslation();
  const logout = useMutation({
    mutationFn: signOut,
  });

  return (
    <Screen>
      <Text variant="title" accessibilityRole="header">
        {t('app.name')}
      </Text>
      <Text tone="muted">{t('app.tagline')}</Text>
      <Text>{t('auth.signedIn')}</Text>
      <Card>
        <Text>{t('app.summary')}</Text>
      </Card>
      <Link href="/stories" asChild>
        <Pressable
          accessibilityRole="link"
          accessibilityLabel={t('stories.open')}
          style={styles.stories}
        >
          <Text variant="button" style={styles.storiesLabel}>
            {t('stories.open')}
          </Text>
        </Pressable>
      </Link>
      <Button
        label={t('auth.logout')}
        onPress={() => {
          logout.mutate();
        }}
        disabled={logout.isPending}
      />
    </Screen>
  );
}

const styles = StyleSheet.create({
  stories: {
    minHeight: minTouchTarget,
    minWidth: minTouchTarget,
    borderRadius: radius.md,
    paddingHorizontal: spacing.md,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.text,
  },
  storiesLabel: {
    color: colors.onAccent,
  },
});
