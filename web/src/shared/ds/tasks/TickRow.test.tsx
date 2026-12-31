/// <reference types="node" />
import { readFileSync } from 'node:fs';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { TickRow } from './TickRow';

describe('TickRow', () => {
  // Today's person tiles at 1024x768: a row with the card's padding wrapped to
  // three lines and did not fit a 1x1. jsdom does no layout, so the rule is read.
  it("steps its padding down to xs in a narrow list, over the card's", () => {
    const sheet = readFileSync(`${import.meta.dirname}/TickRow.module.css`, 'utf8');
    expect(sheet).toMatch(
      /@container \(max-width: 15em\) \{\s*\.row\.row \{\s*padding: var\(--mantine-spacing-xs\);/,
    );
  });

  // Wash the car at 1024x600: the words had 13 px. The group's nowrap prop and the stack's inline
  // flex beat a plain class, so the narrow rule is doubled and the flex is the sheet's, not inline.
  it('wraps its star under the words in a narrow row, over the group and the stack', () => {
    const sheet = readFileSync(`${import.meta.dirname}/TickRow.module.css`, 'utf8');
    expect(sheet).toMatch(/\.inner\.inner \{\s*flex-wrap: wrap;/);
    expect(sheet).toMatch(/\.words\.words \{\s*flex: 1 1 calc\(100% - 3em\);/);
    const source = readFileSync(`${import.meta.dirname}/TickRow.tsx`, 'utf8');
    expect(source).not.toMatch(/<Stack[^>]*flex=/);
  });

  // jsdom cannot run the container query, so what it can see is which detail carries the class
  // the narrow rule hides: a plain one does, an urgent one (late, in coral) does not.
  it.each([
    { detail: 'This week', isDetailUrgent: false, isHideable: true },
    { detail: 'Late', isDetailUrgent: true, isHideable: false },
  ])(
    'a "$detail" detail beside a star is hideable in a narrow row: $isHideable',
    ({ detail, isDetailUrgent, isHideable }) => {
      renderUi(
        <TickRow
          label="Wash the car"
          detail={detail}
          isDetailUrgent={isDetailUrgent}
          aside={<span>3 stars</span>}
          isDone={false}
          onChange={() => undefined}
        />,
      );
      const line = screen.getByText(detail);
      expect(line).toBeInTheDocument();
      expect(line.className.includes('detail')).toBe(isHideable);
    },
  );

  it.each([
    { size: 'md' as const, label: 'Feed the dogs' },
    { size: 'lg' as const, label: 'Make my bed' },
  ])(
    'draws a done row apart from an open one and still undoes it, at $size',
    async ({ size, label }) => {
      const onChange = vi.fn();
      const first = renderUi(
        <TickRow label={label} isDone={false} onChange={onChange} size={size} />,
      );
      const open = screen.getByRole('checkbox', { name: label });
      expect(open).not.toHaveAttribute('data-checked');
      first.unmount();
      renderUi(<TickRow label={label} isDone onChange={onChange} size={size} />);
      const done = screen.getByRole('checkbox', { name: label });
      expect(done).toHaveAttribute('data-checked');
      await userEvent.click(done);
      expect(onChange).toHaveBeenCalledWith(false);
    },
  );

  it('ticks when the row is tapped', async () => {
    const onChange = vi.fn();
    renderUi(
      <TickRow label="Feed the dogs" detail="Before school" isDone={false} onChange={onChange} />,
    );
    const row = screen.getByRole('checkbox', { name: /Feed the dogs/ });
    expect(row).not.toBeChecked();
    expect(screen.getByText('Before school')).toBeVisible();
    await userEvent.click(row);
    expect(onChange).toHaveBeenCalledWith(true);
  });

  it('shows a done job as checked and un-ticks it', async () => {
    const onChange = vi.fn();
    renderUi(<TickRow label="Make my bed" isDone onChange={onChange} size="lg" />);
    const row = screen.getByRole('checkbox', { name: 'Make my bed' });
    expect(row).toBeChecked();
    await userEvent.click(row);
    expect(onChange).toHaveBeenCalledWith(false);
  });

  it.each([
    { name: 'a done row is struck through', isChoice: false, isStruck: true },
    { name: 'a chosen row is drawn as it is', isChoice: true, isStruck: false },
  ])('$name', ({ isChoice, isStruck }) => {
    renderUi(<TickRow label="Penne" isDone onChange={vi.fn()} isChoice={isChoice} />);
    const row = screen.getByRole('checkbox', { name: 'Penne' });
    expect('choice' in row.dataset).toBe(isChoice);
    expect(row.matches('[data-checked]:not([data-choice])')).toBe(isStruck);
  });

  it('a choice row is ticked and unticked with the space key', async () => {
    const onChange = vi.fn();
    renderUi(<TickRow label="Penne" isDone isChoice onChange={onChange} />);
    await userEvent.tab();
    expect(screen.getByRole('checkbox', { name: 'Penne' })).toHaveFocus();
    await userEvent.keyboard(' ');
    expect(onChange).toHaveBeenCalledWith(false);
  });
});

describe('a locked TickRow', () => {
  it('is quiet, says why in its name, and does not tick', async () => {
    const onChange = vi.fn();
    renderUi(
      <TickRow
        label="Feed the cat"
        isDone={false}
        onChange={onChange}
        isLocked
        lockedNote="Fi's job"
      />,
    );
    const row = screen.getByRole('checkbox', { name: "Feed the cat, Fi's job" });
    expect(row).toHaveAttribute('aria-disabled', 'true');
    expect(row).toHaveAttribute('data-locked');
    await userEvent.click(row);
    expect(onChange).not.toHaveBeenCalled();
  });

  it('is skipped by Tab, which goes to the next row', async () => {
    renderUi(
      <>
        <TickRow
          label="Locked job"
          isDone={false}
          onChange={vi.fn()}
          isLocked
          lockedNote="Fi's job"
        />
        <TickRow label="Open job" isDone={false} onChange={vi.fn()} />
      </>,
    );
    await userEvent.tab();
    expect(screen.getByRole('checkbox', { name: 'Open job' })).toHaveFocus();
  });

  // Kitchen at 1920 zooms its tiles to 0.95, and a row drew at 43 px. jsdom does no layout.
  it('is at least a finger tall', () => {
    const sheet = readFileSync(`${import.meta.dirname}/TickRow.module.css`, 'utf8');
    expect(sheet).toMatch(/\.row \{\s*min-height: var\(--wall-touch\);/);
  });
});
