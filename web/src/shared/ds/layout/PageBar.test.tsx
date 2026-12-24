import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Button } from '../base/Button';
import { PageBar } from './PageBar';

// jsdom lays nothing out: every control is 120px wide, the row this wide.
function widths(row: number) {
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(row);
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(120);
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe('PageBar', () => {
  it.each([
    ['a wide window', 1400, false],
    ['a phone', 340, true],
  ])("%s keeps the page's own action in the row; Arrange folds", async (_name, row, isFolded) => {
    widths(row);
    renderUi(
      <PageBar
        title="Goals"
        actions={<Button kind="family">Add goal</Button>}
        tools={<Button>Arrange</Button>}
      />,
    );
    expect(screen.getByRole('button', { name: 'Add goal' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Arrange' }) === null).toBe(isFolded);
    if (!isFolded) return;
    await userEvent.click(screen.getByRole('button', { name: 'More controls' }));
    expect(screen.getByRole('group', { name: 'More controls' })).toContainElement(
      screen.getByRole('button', { name: 'Arrange' }),
    );
  });

  it('gives the trail link a touch-size hit area and opens the page above', async () => {
    widths(1400);
    const opened: string[] = [];
    renderUi(
      <PageBar
        title="Our year"
        crumbs={[
          {
            label: 'Goals',
            onOpen: () => {
              opened.push('Goals');
            },
          },
        ]}
      />,
    );
    const link = screen.getByRole('button', { name: 'Goals' });
    expect(link).toHaveClass(/hit/);
    await userEvent.click(link);
    expect(opened).toEqual(['Goals']);
  });
});
