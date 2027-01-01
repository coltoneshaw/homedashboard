import { describe, expect, it } from 'vitest';
import { modules } from './modules';

const widgets = modules.flatMap((module) =>
  (module.widgets ?? []).map((widget) => ({ id: widget.id, widget })),
);

describe("every widget's parse, given nothing stored", () => {
  // The catalogue's settingKeys are the keys of `parse(undefined)`, and the
  // server's tile-sight test reads them: a key left out escapes its check.
  it.each(widgets)('$id returns a key for every field it edits', ({ widget }) => {
    expect(widget.settingKeys).toEqual(expect.arrayContaining(widget.fields.map((f) => f.key)));
  });

  it.each([{ id: 'chores.week', keys: ['date'] }])('$id keeps $keys', ({ id, keys }) => {
    expect(widgets.find((w) => w.id === id)?.widget.settingKeys).toEqual(keys);
  });
});
