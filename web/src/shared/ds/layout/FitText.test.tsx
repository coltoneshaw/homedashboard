import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { FitText } from './FitText';

/**
A room of the given size, and words four times as wide as their font size
and as tall as it: at 50 pixels they fill a room 200 wide.
*/
function room(width: number, height: number) {
  const size = (element: HTMLElement) => Number(element.style.fontSize.replace('px', ''));
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(width);
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(height);
  vi.spyOn(HTMLElement.prototype, 'scrollWidth', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return size(this) * 4;
  });
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (
    this: HTMLElement,
  ) {
    return size(this);
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

describe('FitText', () => {
  it.each([
    { what: 'grows until the width is full', width: 200, height: 100, largest: 400, size: '50px' },
    { what: 'grows until the height is full', width: 400, height: 30, largest: 400, size: '30px' },
    { what: 'stops at its largest', width: 2000, height: 1000, largest: 90, size: '90px' },
    { what: 'never goes under 8 pixels', width: 4, height: 4, largest: 400, size: '8px' },
    { what: 'leaves the size alone with no room yet', width: 0, height: 0, largest: 400, size: '' },
  ])('$what', ({ width, height, largest, size }) => {
    room(width, height);
    renderUi(
      <FitText largest={largest} signature="a">
        Swimming bags
      </FitText>,
    );
    expect(screen.getByText('Swimming bags').style.fontSize).toBe(size);
  });
});
