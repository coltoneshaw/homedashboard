import { describe, expect, it } from 'vitest';
import { task } from '@/test/wireFixtures';
import { changeOf, draftOf } from './taskDraft';

const given = task({ title: 'Pack the books', due: '2026-12-28', note: 'Blue bag' });

describe('what a saved form sends', () => {
  it.each([
    { name: 'nothing when nothing changed', draft: {}, sends: {} },
    {
      name: 'a new title, trimmed',
      draft: { title: ' Pack the bag ' },
      sends: { title: 'Pack the bag' },
    },
    { name: 'a new due day', draft: { due: '2026-12-30' }, sends: { due: '2026-12-30' } },
    { name: 'clearDue when the day is taken away', draft: { due: '' }, sends: { clearDue: true } },
    { name: 'a new note', draft: { note: '' }, sends: { note: '' } },
  ])('$name', ({ draft, sends }) => {
    expect(changeOf({ ...draftOf(given), ...draft }, given)).toEqual(sends);
  });

  it('starts a task with no due day as an empty day', () => {
    expect(draftOf(task())).toEqual({ title: 'Pack the library books', due: '', note: '' });
  });
});
