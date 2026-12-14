import { describe, expect, it } from 'vitest';
import { cx } from './cx';

const classes = { root: 'Block_root_x1', active: 'Block_active_x2', done: 'Block_done_x3' };

describe('cx', () => {
  it('joins the module classes for the names given', () => {
    expect(cx(classes, 'root', 'active')).toBe('Block_root_x1 Block_active_x2');
  });

  it('drops falsy entries', () => {
    const isActive = false as boolean;
    expect(cx(classes, 'root', isActive && 'active', null, undefined, '', 'done')).toBe(
      'Block_root_x1 Block_done_x3',
    );
  });

  it("appends a caller's className as it is", () => {
    expect(cx(classes, 'root', { className: 'page-hero' })).toBe('Block_root_x1 page-hero');
  });

  it("ignores a caller's className that is missing or empty", () => {
    expect(cx(classes, 'root', { className: undefined })).toBe('Block_root_x1');
    expect(cx(classes, 'root', { className: '' })).toBe('Block_root_x1');
  });

  it('throws on a name the module does not have', () => {
    expect(() => cx(classes, 'root', 'actve')).toThrow('cx: the CSS module has no class "actve"');
  });
});
