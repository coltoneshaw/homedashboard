import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MoreForParents } from './MoreForParents';

describe('MoreForParents', () => {
  it('says more is for parents and nothing about what', async () => {
    const onAsk = vi.fn();
    renderUi(<MoreForParents onAsk={onAsk} />);
    const control = screen.getByRole('button', {
      name: 'More for parents · PIN',
    });
    expect(control.textContent).not.toMatch(/\d/);
    await userEvent.click(control);
    expect(onAsk).toHaveBeenCalledOnce();
  });

  it('draws the same words as a tile', () => {
    renderUi(<MoreForParents onAsk={vi.fn()} form="tile" />);
    expect(screen.getByRole('button', { name: 'More for parents · PIN' })).toBeVisible();
  });
});
