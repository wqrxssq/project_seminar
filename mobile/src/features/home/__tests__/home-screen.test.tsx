import { render, screen } from '@testing-library/react-native';

import '@/shared/i18n';
import { HomeScreen } from '@/features/home/screens/home-screen';

describe('HomeScreen', () => {
  it('shows the product name and tagline in russian', async () => {
    await render(<HomeScreen />);

    expect(screen.getByRole('header', { name: 'Квартирник' })).toBeOnTheScreen();
    expect(screen.getByText('Цифровой паспорт квартиры')).toBeOnTheScreen();
  });
});
