import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { FlowBar } from './FlowBar';

describe('FlowBar', () => {
  it.each([
    { name: 'the first step', props: { next: 'Next' }, shown: ['Next'], hidden: ['Back', 'Skip'] },
    {
      name: 'a skippable step',
      props: { next: 'Next', onBack: vi.fn(), onSkip: vi.fn() },
      shown: ['Back', 'Skip', 'Next'],
      hidden: [],
    },
  ])('on $name draws only what it can do', ({ props, shown, hidden }) => {
    renderUi(<FlowBar {...props} onNext={vi.fn()} />);
    for (const name of shown) expect(screen.getByRole('button', { name })).toBeInTheDocument();
    for (const name of hidden) expect(screen.queryByRole('button', { name })).toBeNull();
  });

  it('with no Next, Skip is the only strong button', () => {
    renderUi(<FlowBar onSkip={vi.fn()} />);
    expect(screen.getByRole('button', { name: 'Skip' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Next' })).toBeNull();
  });

  it('presses Back, Skip and Next', async () => {
    const [onBack, onSkip, onNext] = [vi.fn(), vi.fn(), vi.fn()];
    renderUi(<FlowBar next="Next" onBack={onBack} onSkip={onSkip} onNext={onNext} />);
    for (const name of ['Back', 'Skip', 'Next']) {
      await userEvent.click(screen.getByRole('button', { name }));
    }
    expect([onBack, onSkip, onNext].map((f) => f.mock.calls.length)).toEqual([1, 1, 1]);
  });
});
