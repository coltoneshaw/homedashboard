import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { useActiveTheme } from './useActiveTheme';

function ThemeName() {
  const theme = useActiveTheme();
  return (
    <p>
      {theme.name}, {theme.decoration}
    </p>
  );
}

describe('useActiveTheme', () => {
  it('is the Everyday preset until the themes package gives it a query', () => {
    renderUi(<ThemeName />);
    expect(screen.getByText('Everyday, none')).toBeInTheDocument();
  });
});
