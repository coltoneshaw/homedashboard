import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Segments } from './Segments';

describe('Segments', () => {
  it('says how far along it is', () => {
    renderUi(<Segments total={20} filled={12} label="Read 20 books" />);
    expect(screen.getByRole('img', { name: 'Read 20 books: 12 of 20' })).toBeVisible();
  });
});
