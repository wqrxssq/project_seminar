import { fireEvent, renderRouter, screen } from 'expo-router/testing-library';

import RootLayout from '@/app/_layout';
import Index from '@/app/index';
import NotFound from '@/app/+not-found';

const routes = { _layout: RootLayout, index: Index, '+not-found': NotFound };

describe('navigation', () => {
  it('opens the home screen at /', async () => {
    await renderRouter(routes, { initialUrl: '/' });

    expect(screen).toHavePathname('/');
    expect(screen.getByRole('header', { name: 'Квартирник' })).toBeOnTheScreen();
  });

  it('leads from an unknown path back home', async () => {
    await renderRouter(routes, { initialUrl: '/nope' });

    expect(screen.getByRole('header', { name: 'Такой страницы нет' })).toBeOnTheScreen();

    await fireEvent.press(screen.getByRole('link', { name: 'На главную' }));

    expect(screen).toHavePathname('/');
    expect(screen.getByRole('header', { name: 'Квартирник' })).toBeOnTheScreen();
  });
});
