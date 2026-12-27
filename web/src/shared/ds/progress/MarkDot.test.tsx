import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MarkDot } from './MarkDot';

describe('MarkDot', () => {
  it.each([
    ['a marked point draws a dot', { isMarked: true }, 10, 1],
    ['an unmarked point draws none', { isMarked: false }, 10, 0],
    ['a point with no mark draws none', {}, 10, 0],
    ['a point with no place draws none', { isMarked: true }, undefined, 0],
  ])('%s', (_name, payload, cx, dots) => {
    const { container } = renderUi(
      <svg>
        <MarkDot cx={cx} cy={20} stroke="#123456" payload={payload} index={0} />
      </svg>,
    );
    expect(container.querySelectorAll('circle')).toHaveLength(dots);
  });
});
