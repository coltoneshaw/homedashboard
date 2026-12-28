import { describe, expect, it } from 'vitest';
import { repeat, task } from '@/test/wireFixtures';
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
    {
      name: 'a rule given',
      draft: { repeat: repeat({ every: 'day', weekdays: 0 }) },
      sends: { repeat: repeat({ every: 'day', weekdays: 0 }) },
    },
  ])('$name', ({ draft, sends }) => {
    expect(changeOf({ ...draftOf(given), ...draft }, given)).toEqual(sends);
  });

  it('starts a task with no due day as an empty day', () => {
    expect(draftOf(task())).toEqual({
      title: 'Pack the library books',
      due: '',
      note: '',
      repeat: null,
    });
  });

  const weekly = task({ repeat: repeat(), repeatLabel: 'Every week on Wednesday' });
  it.each([
    {
      name: 'nothing for the same rule',
      repeat: repeat(),
      sends: {},
    },
    {
      name: 'a new rule',
      repeat: repeat({ every: 'month', weekdays: 0 }),
      sends: { repeat: repeat({ every: 'month', weekdays: 0 }) },
    },
    { name: 'clearRepeat when it happens once', repeat: null, sends: { clearRepeat: true } },
  ])('a repeating to-do sends $name', ({ repeat: rule, sends }) => {
    expect(changeOf({ ...draftOf(weekly), repeat: rule }, weekly)).toEqual(sends);
  });
});
