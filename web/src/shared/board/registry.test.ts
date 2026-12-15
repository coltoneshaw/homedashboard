import { describe, expect, it } from 'vitest';
import { defineModule } from './module';
import { createRegistry } from './registry';
import { defineWidget, noSettings } from './widget';

const clock = () =>
  defineWidget({
    id: 'a.clock',
    name: 'Clock',
    sizes: ['1x1'],
    parse: noSettings,
    Component: () => null,
  });

describe('createRegistry', () => {
  it('refuses two widgets with one id', () => {
    const twice = defineModule({ id: 'a', name: 'A', widgets: [clock(), clock()] });
    expect(() => createRegistry([twice])).toThrow('Two widgets are called "a.clock"');
  });

  it('finds a widget by id, and nothing for one no module brings', () => {
    const registry = createRegistry([defineModule({ id: 'a', name: 'A', widgets: [clock()] })]);
    expect(registry.widget('a.clock')?.name).toBe('Clock');
    expect(registry.widget('b.gone')).toBeUndefined();
  });
});
