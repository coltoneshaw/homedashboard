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

const both = () =>
  defineWidget({
    id: 'a.both',
    name: 'Both',
    sizes: ['1x1'],
    needsModules: ['b'],
    parse: noSettings,
    Component: () => null,
  });
const ids = (widgets: readonly { id: string }[] | undefined) => widgets?.map((each) => each.id);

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

  it('leaves out a widget whose needed module is off', () => {
    // The list the registry is given is the modules that are on, so B being absent is B off.
    const registry = createRegistry([
      defineModule({ id: 'a', name: 'A', widgets: [clock(), both()] }),
    ]);
    expect(registry.widget('a.both')).toBeUndefined();
    expect(ids(registry.widgets)).toEqual(['a.clock']);
    expect(ids(registry.modules[0]?.widgets)).toEqual(['a.clock']);
  });

  it('brings it back when the needed module is on', () => {
    const registry = createRegistry([
      defineModule({ id: 'a', name: 'A', widgets: [clock(), both()] }),
      defineModule({ id: 'b', name: 'B' }),
    ]);
    expect(registry.widget('a.both')?.name).toBe('Both');
    expect(ids(registry.widgets)).toEqual(['a.clock', 'a.both']);
    expect(ids(registry.modules[0]?.widgets)).toEqual(['a.clock', 'a.both']);
  });
});
