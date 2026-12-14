import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { ColorSwatch } from './ColorSwatch';

describe('ColorSwatch', () => {
  it('shows the colour as a square with its value beside it', () => {
    renderUi(<ColorSwatch color="#9be7b8" />, { theme: 'admin' });
    expect(screen.getByRole('img', { name: '#9be7b8' })).toBeInTheDocument();
    expect(screen.getByText('#9be7b8')).toBeInTheDocument();
  });

  it('says what the colour is when given a label', () => {
    renderUi(<ColorSwatch color="#ffe37a" label="Accent" />, { theme: 'admin' });
    expect(screen.getByRole('img', { name: 'Accent' })).toBeInTheDocument();
    expect(screen.getByText('Accent')).toBeInTheDocument();
  });

  it('can be the square alone', () => {
    renderUi(<ColorSwatch color="#ffe37a" label="Accent" bare />, { theme: 'admin' });
    expect(screen.getByRole('img', { name: 'Accent' })).toBeInTheDocument();
    expect(screen.queryByText('Accent')).not.toBeInTheDocument();
  });
});
