import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumberField } from './NumberField';
import { PressRow } from './PressRow';
import { TextLink } from './TextLink';

interface CounterProperties {
  hideControls?: boolean;
  start?: number | string;
  min?: number;
  max?: number;
  step?: number;
}

function Counter({ hideControls = false, start = 3, min, max, step }: CounterProperties) {
  const [count, setCount] = useState<number | string>(start);
  return (
    <NumberField
      label="Servings"
      value={count}
      onChange={setCount}
      hideControls={hideControls}
      {...(min !== undefined && { min })}
      {...(max !== undefined && { max })}
      {...(step !== undefined && { step })}
    />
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

  // Its value is always seen between the two buttons: room for a few digits, a dash when blank.
  it.each([
    { name: 'a blank one', start: '', placeholder: '–' },
    { name: 'one with a value', start: 12, placeholder: '–' },
  ])('at the wall $name keeps room for its value', ({ start, placeholder }) => {
    document.documentElement.dataset['wall'] = '';
    renderUi(<Counter start={start} />);
    const field = screen.getByRole('textbox', { name: 'Servings' });
    expect(field).toHaveAttribute('placeholder', placeholder);
    const root = field.closest<HTMLElement>('[style*="min-width"]');
    expect(root?.style.minWidth).toBe('calc(3ch + 2 * var(--wall-touch))');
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

  it('keeps both buttons at the wall when the number has a unit, the unit before More', async () => {
    document.documentElement.dataset['wall'] = '';
    renderUi(<NumberField label="Barbell weight" unit="lb" defaultValue={45} step={0.5} />);
    const field = screen.getByRole('textbox', { name: 'Barbell weight' });
    expect(screen.getByText('lb')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'More' }));
    expect(field).toHaveValue('45.5');
    await userEvent.click(screen.getByRole('button', { name: 'Fewer' }));
    expect(field).toHaveValue('45');
  });

  it.each([
    { name: 'More at the max stays at the max', start: 10, max: 10, press: 'More', shown: '10' },
    { name: 'Fewer at the min stays at the min', start: 1, min: 1, press: 'Fewer', shown: '1' },
    { name: 'a step of 5 goes up by 5', start: 10, step: 5, press: 'More', shown: '15' },
    { name: 'a step of 5 goes down by 5', start: 10, step: 5, press: 'Fewer', shown: '5' },
    {
      name: 'More stops at the max when a step would pass it',
      start: 8,
      max: 10,
      step: 5,
      press: 'More',
      shown: '10',
    },
  ])('$name', async ({ name: _name, press, shown, ...bounds }) => {
    document.documentElement.dataset['wall'] = '';
    renderUi(<Counter {...bounds} />);
    await userEvent.click(screen.getByRole('button', { name: press }));
    expect(screen.getByRole('textbox', { name: 'Servings' })).toHaveValue(shown);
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
