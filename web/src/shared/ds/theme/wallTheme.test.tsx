import { Button, Title } from '@mantine/core';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';

function height(name: string): string {
  return screen.getByRole('button', { name }).style.getPropertyValue('--button-height');
}

describe('wall theme', () => {
  it('folds the five Mantine sizes into three', () => {
    renderUi(
      <>
        <Button size="xs">Extra small</Button>
        <Button size="sm">Small</Button>
        <Button size="xl">Extra large</Button>
        <Button size="lg">Large</Button>
      </>,
    );
    expect(height('Extra small')).toBe(height('Small'));
    expect(height('Extra large')).toBe(height('Large'));
    expect(height('Small')).not.toBe(height('Large'));
  });

  it('leaves Admin as stock Mantine', () => {
    renderUi(<Button>Save</Button>, { surface: 'admin' });
    expect(
      screen.getByRole('button', { name: 'Save' }).style.getPropertyValue('--button-bd'),
    ).not.toContain('--wall-border');
  });

  it('draws headings from the theme', () => {
    renderUi(<Title order={2}>Our goals</Title>);
    expect(screen.getByRole('heading', { level: 2, name: 'Our goals' })).toBeVisible();
  });
});
