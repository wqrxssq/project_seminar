import { Link } from 'expo-router';
import { useTranslation } from 'react-i18next';
import { Pressable, StyleSheet } from 'react-native';

import { minTouchTarget } from '@/shared/theme/tokens';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

export function NotFoundScreen() {
  const { t } = useTranslation();

  return (
    <Screen>
      <Text variant="title" accessibilityRole="header">
        {t('notFound.title')}
      </Text>
      <Link href="/" replace asChild>
        <Pressable
          accessibilityRole="link"
          accessibilityLabel={t('notFound.goHome')}
          style={styles.link}
        >
          <Text variant="link">{t('notFound.goHome')}</Text>
        </Pressable>
      </Link>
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
