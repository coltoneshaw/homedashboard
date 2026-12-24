import { MantineProvider } from '@mantine/core';
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { PersonAvatar } from '../people/PersonAvatar';
import { adminTheme } from './adminTheme';
import { personColours, surfaces } from './tokens';

const READABLE = 4.5;

function luminance(hex: string): number {
  const linear = (at: number) => {
    const value = Number.parseInt(hex.slice(at, at + 2), 16) / 255;
    return value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * linear(1) + 0.7152 * linear(3) + 0.0722 * linear(5);
}

function contrast(one: string, other: string): number {
  const light = Math.max(luminance(one), luminance(other));
  const dark = Math.min(luminance(one), luminance(other));
  return (light + 0.05) / (dark + 0.05);
}

describe('a face in Admin', () => {
  it.each(personColours)('reads on $name', ({ value }) => {
    render(
      <MantineProvider theme={adminTheme}>
        <PersonAvatar name="Alex" color={value} />
      </MantineProvider>,
    );
    const face = screen.getByText('A').closest('.mantine-Avatar-root');
    // The fill is the person's color, drawn solid, and the initial is the theme's dark text.
    expect(face).toHaveAttribute('data-variant', 'filled');
    expect(face).toHaveStyle({ '--avatar-color': surfaces.light.text });
    expect(contrast(surfaces.light.text, value)).toBeGreaterThanOrEqual(READABLE);
  });
});
