import { QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react-native';

import { queryClient } from '@/api/query-client';
import { HomeScreen } from '@/features/home/screens/home-screen';
import '@/shared/i18n';

describe('HomeScreen', () => {
  it('shows the product name and tagline in russian', async () => {
    await render(
      <QueryClientProvider client={queryClient}>
        <HomeScreen />
      </QueryClientProvider>,
    );

    expect(screen.getByRole('header', { name: 'Квартирник' })).toBeOnTheScreen();
    expect(screen.getByText('Цифровой паспорт квартиры')).toBeOnTheScreen();
    expect(screen.getByRole('link', { name: 'Сторис' })).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Выйти' })).toBeOnTheScreen();
  });
});
