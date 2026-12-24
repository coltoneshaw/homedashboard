import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumberField } from './NumberField';
import { PressRow } from './PressRow';
import { TextLink } from './TextLink';

function Counter({ hideControls = false }: { hideControls?: boolean }) {
  const [count, setCount] = useState<number | string>(3);
  return (
    <NumberField label="Servings" value={count} onChange={setCount} hideControls={hideControls} />
  );
}

afterEach(() => {
  delete document.documentElement.dataset['wall'];
});

// A finger gets two buttons it can press; a mouse keeps the small stacked ones.
describe('NumberField', () => {
  it('draws no touch buttons with a mouse', () => {
    renderUi(<Counter />);
    expect(screen.queryByRole('button', { name: 'More' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Fewer' })).not.toBeInTheDocument();
  });

  it('steps with two buttons beside the field at the wall', async () => {
    document.documentElement.dataset['wall'] = '';
    renderUi(<Counter />);
    const field = screen.getByRole('textbox', { name: 'Servings' });
    await userEvent.click(screen.getByRole('button', { name: 'More' }));
    expect(field).toHaveValue('4');
    await userEvent.click(screen.getByRole('button', { name: 'Fewer' }));
    await userEvent.click(screen.getByRole('button', { name: 'Fewer' }));
    expect(field).toHaveValue('2');
  });

  it('keeps no buttons when the caller hides the controls', () => {
    document.documentElement.dataset['wall'] = '';
    renderUi(<Counter hideControls />);
    expect(screen.queryByRole('button', { name: 'More' })).not.toBeInTheDocument();
  });
});

describe('TextLink', () => {
  it.each([
    { name: 'standalone', isStandalone: true, has: true },
    { name: 'in a sentence', isStandalone: false, has: false },
  ])('$name: hit area', ({ isStandalone, has }) => {
    renderUi(
      <TextLink href="/x" isStandalone={isStandalone}>
        Logs
      </TextLink>,
    );
    expect(screen.getByRole('link', { name: 'Logs' }).className.includes('hit')).toBe(has);
  });
});

describe('PressRow', () => {
  it.each([
    { name: 'a line of words', isTall: false, has: 'press' },
    { name: 'a tall button', isTall: true, has: 'tall' },
  ])('$name carries the press rule', ({ isTall, has }) => {
    renderUi(<PressRow isTall={isTall}>Open Read 12 books</PressRow>);
    expect(screen.getByRole('button', { name: 'Open Read 12 books' }).className).toContain(has);
  });

  it('is a link when given a link', () => {
    renderUi(
      <PressRow component="a" href="/goals">
        Goals
      </PressRow>,
    );
    expect(screen.getByRole('link', { name: 'Goals' }).className).toContain('press');
  });
});
