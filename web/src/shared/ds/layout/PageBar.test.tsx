import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Button } from '../base/Button';
import { Title } from '../base/Title';
import { PageBar } from './PageBar';

// jsdom lays nothing out: every control is 120px wide, the More button the
// 44px of a md icon button, the row this wide.
function widths(row: number) {
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(row);
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function width(
    this: HTMLElement,
  ) {
    return this.getAttribute('aria-label') === 'More controls' ? 44 : 120;
  });
}

// The row measures on the shared queue, a microtask after the commit, and a
// fold that moves the controls asks once more.
async function settle() {
  for (const _pass of [1, 2, 3]) {
    await act(async () => {
      await Promise.resolve();
    });
  }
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
    await settle();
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

describe('PageBar title', () => {
  // The title is the page's h1, and is drawn at the size it always was: a level 2.
  it.each([
    ['alone', undefined],
    ['with what the page shows now', 'December 14 to 20'],
  ])('is a level 1 heading drawn as a level 2, %s', (_name, detail) => {
    renderUi(
      <>
        <PageBar title="Goals" {...(detail ? { detail } : {})} />
        <Title order={2} data-testid="level2">
          Level 2
        </Title>
      </>,
    );
    const title = screen.getByRole('heading', { level: 1 });
    const level2 = screen.getByTestId('level2');
    for (const variable of ['--title-fz', '--title-lh', '--title-fw']) {
      const drawn = title.style.getPropertyValue(variable);
      expect(drawn).not.toBe('');
      expect(drawn).toBe(level2.style.getPropertyValue(variable));
    }
  });
});
