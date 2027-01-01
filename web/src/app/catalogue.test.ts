import { describe, expect, it } from 'vitest';
import { catalogueOf } from '@/shared/board';
import { modules } from './modules';

describe('the catalogue', () => {
  // `make catalogue` rewrites the file. Here a difference fails, so a change
  // to what a module brings shows in review as a change to the file.
  it('is committed as docs/catalogue.json, and current', async () => {
    const now = `${JSON.stringify({ modules: catalogueOf(modules) }, undefined, 2)}\n`;
    await expect(now).toMatchFileSnapshot('../../../docs/catalogue.json');
  });

  // settingKeys is what each parse keeps, and the server holds every key
  // that names a thing to a check. A field the parse drops would escape it.
  it.each(
    catalogueOf(modules).flatMap((module) =>
      module.widgets.flatMap((widget) =>
        widget.settings.map((field) => ({ widget, key: field.key })),
      ),
    ),
  )('keeps $widget.id field $key in its settingKeys', ({ widget, key }) => {
    expect(widget.settingKeys).toContain(key);
  });
});
