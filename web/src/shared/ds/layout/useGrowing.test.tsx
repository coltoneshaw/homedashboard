import { act, render, waitFor } from '@testing-library/react';
import { useRef, useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { useGrowing } from './useGrowing';
import type { Grown } from './useGrowing';

// jsdom lays nothing out: what the growing tile's content needs is set here.
const content = { need: 50 };

afterEach(() => {
  vi.restoreAllMocks();
});

function Grid({ onGrown }: { onGrown: (grown: Grown) => void }) {
  const grid = useRef<HTMLDivElement>(null);
  const [, setShown] = useState<Grown>({});
  useGrowing({
    grid,
    sizes: ['2x1', '2x1'],
    height: 100,
    gap: 10,
    setGrown: (next) => {
      onGrown(next);
      setShown(next);
    },
  });
  return (
    <div ref={grid}>
      <div data-sized="">
        <div>plain</div>
      </div>
      <div data-sized="" data-grows="" data-testid="grows">
        <div data-testid="body">loading</div>
      </div>
    </div>
  );
}

describe('useGrowing', () => {
  it.each([
    ['content that fits keeps its size', 50, undefined],
    ['content two rows tall takes two', 200, '2'],
    ['content three rows tall takes three', 300, '3'],
  ])('%s', (_name, grown, rows) => {
    content.need = grown;
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(() => content.need);
    const { getByTestId } = render(<Grid onGrown={() => undefined} />);
    expect(getByTestId('grows').style.getPropertyValue('--grow-rows') || undefined).toBe(rows);
  });

  it('measures again when what is in a growing tile changes after the first pass', async () => {
    content.need = 50;
    vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(() => content.need);
    const seen: Grown[] = [];
    const { getByTestId } = render(
      <Grid
        onGrown={(grown) => {
          seen.push(grown);
        }}
      />,
    );
    expect(seen.at(-1)).toEqual({});
    // The query answers: the month grid replaces "loading" and is three rows tall.
    content.need = 300;
    act(() => {
      getByTestId('body').textContent = 'the month';
    });
    await waitFor(() => {
      expect(seen.at(-1)).toEqual({ 1: 3 });
    });
    expect(getByTestId('grows').style.getPropertyValue('--grow-rows')).toBe('3');
  });
});
