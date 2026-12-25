import { readFileSync } from 'node:fs';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { IsRowShort } from '../lists/inListItem';
import { EventLine } from './EventLine';

const line = { id: 'a', text: 'Piano lesson', colors: [] };

describe('a pressed line in a list with room', () => {
  it.each([
    { isTall: true, has: 1 },
    { isTall: false, has: 0 },
  ])('isTall $isTall marks $has', ({ isTall, has }) => {
    renderUi(<EventLine line={line} size="sm" isTall={isTall} onPick={() => undefined} />);
    expect(document.querySelectorAll('[data-tall]')).toHaveLength(has);
  });
});

describe('a line of the calendar', () => {
  it.each([
    { size: 'sm' as const, isPress: true },
    { size: 'xs' as const, isPress: true },
    { size: 'sm' as const, isPress: false },
  ])('size $size, pressable $isPress, is marked pressable: $isPress', ({ size, isPress }) => {
    renderUi(<EventLine line={line} size={size} {...(isPress && { onPick: () => undefined })} />);
    if (isPress) expect(screen.getByRole('button')).toHaveAttribute('data-press');
    else expect(screen.queryByRole('button')).toBeNull();
    expect(document.querySelectorAll('[data-press]')).toHaveLength(isPress ? 1 : 0);
  });
});

describe('the only row a list has room for, shortened', () => {
  it.each([
    { isShort: true, names: 0, cut: 1 },
    { isShort: false, names: 1, cut: 0 },
  ])('short $isShort: names shown $names, words on one line $cut', ({ isShort, names, cut }) => {
    renderUi(
      <IsRowShort value={isShort}>
        <EventLine line={{ ...line, names: 'Alex + Jo' }} size="sm" />
      </IsRowShort>,
    );
    expect(screen.queryAllByText('Alex + Jo')).toHaveLength(names);
    expect(screen.queryAllByTitle('Piano lesson')).toHaveLength(cut);
  });
});

// jsdom does no layout, so a touch's height is checked in the style sheets that carry it.
describe("a pressable row's height", () => {
  it.each([
    {
      file: 'EventLine.module.css',
      pattern: /\.line\[data-press\]\[data-tall\] \{\s*min-height: var\(--wall-touch\)/,
    },
    { file: 'DaySchedule.module.css', pattern: /\.moreEvent \{\s*min-height: var\(--wall-touch\)/ },
  ])('is the wall touch size in $file', ({ file, pattern }) => {
    expect(readFileSync(`src/shared/ds/calendar/${file}`, 'utf8')).toMatch(pattern);
  });
});
