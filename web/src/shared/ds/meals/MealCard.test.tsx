import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MealCard } from './MealCard';

const meal = { title: 'Pasta bake', photo: '/pasta.png', note: '45 minutes', toBuy: 1 };

describe('MealCard', () => {
  it.each([
    { name: 'full card', isCompact: false, hasPicture: true },
    { name: 'compact card', isCompact: true, hasPicture: false },
  ])('$name: the name always shows, the picture only when roomy', ({ isCompact, hasPicture }) => {
    renderUi(<MealCard day="Wed 23" isCompact={isCompact} meal={meal} onOpen={() => undefined} />);
    expect(screen.getByRole('heading', { name: 'Pasta bake' })).toBeVisible();
    expect(screen.getByText('Wed 23')).toBeVisible();
    expect(screen.queryByRole('img', { name: 'Pasta bake' }) !== null).toBe(hasPicture);
  });

  it.each([
    { name: 'full', isCompact: false },
    { name: 'compact', isCompact: true },
  ])('$name: a day with nothing planned offers a pick', ({ isCompact }) => {
    renderUi(<MealCard day="Sun 27" isCompact={isCompact} onPick={() => undefined} />);
    expect(screen.getByRole('button', { name: 'Pick a dinner' })).toBeVisible();
  });
});
