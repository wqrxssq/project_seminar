import { renderRouter, screen } from 'expo-router/testing-library';

import Index from '@/app/index';
import NotFound from '@/app/+not-found';

const routes = { index: Index, '+not-found': NotFound };

describe('navigation', () => {
  it('opens the home screen at /', async () => {
    await renderRouter(routes, { initialUrl: '/' });

    expect(screen).toHavePathname('/');
    expect(screen.getByText('Квартирник')).toBeOnTheScreen();
  });

  it('shows not found for an unknown path', async () => {
    await renderRouter(routes, { initialUrl: '/nope' });

    expect(screen.getByText('Такой страницы нет')).toBeOnTheScreen();
  });
});
