import { useMutation } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { signOut } from '@/features/auth/api';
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
