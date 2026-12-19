import { useTranslation } from 'react-i18next';

import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

export function HomeScreen() {
  const { t } = useTranslation();

  return (
    <Screen>
      <Text variant="title" accessibilityRole="header">
        {t('app.name')}
      </Text>
      <Text tone="muted">{t('app.tagline')}</Text>
      <Card>
        <Text>{t('app.summary')}</Text>
      </Card>
    </Screen>
  );
}
