import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { colton, winston } from '@/test/fixtures';
import { renderUi } from '@/test/renderUi';
import { Avatar } from './Avatar';

describe('Avatar', () => {
  it("shows a person's initial and is named after them", () => {
    renderUi(<Avatar person={colton} size={72} />);
    const face = screen.getByRole('img', { name: 'Colton' });
    expect(face).toHaveTextContent('C');
    expect(face.style.getPropertyValue('--person')).toBe(colton.color);
  });

  it('says how many things are left', () => {
    renderUi(<Avatar person={colton} size={72} badge={2} />);
    const face = screen.getByRole('img', { name: 'Colton, 2 left' });
    expect(face).toHaveTextContent('C2');
  });

  it('shows no badge when nothing is left', () => {
    renderUi(<Avatar person={winston} size={72} badge={0} />);
    expect(screen.getByRole('img', { name: 'Winston' })).toHaveTextContent(/^W$/);
  });

  it('is the whole family when asked', () => {
    renderUi(<Avatar family size={40} />);
    expect(screen.getByRole('img', { name: 'Everyone' })).toHaveTextContent('All');
  });

  it('is a link when it goes somewhere', () => {
    renderUi(<Avatar person={winston} size={72} badge={6} ring fill="surface" to="/me/4" />);
    expect(screen.getByRole('link', { name: 'Winston, 6 left' })).toHaveAttribute('href', '/me/4');
  });
});
