import { describe, expect, it } from 'vitest';
import { task } from '@/test/wireFixtures';
import { inputOf, rowChangeOf, rowOf } from './taskRow';

const given = task({ id: 5, title: 'Pack', personId: 3, due: '2026-12-28', note: 'Bag' });

describe("Admin's task rows", () => {
  it.each([
    {
      name: 'a bare title',
      row: { title: ' Pack ', due: '', note: '' },
      sends: { title: 'Pack', personId: 3 },
    },
    {
      name: 'a due day and a note',
      row: { title: 'Pack', due: '2026-12-30', note: ' Bag ' },
      sends: { title: 'Pack', personId: 3, due: '2026-12-30', note: 'Bag' },
    },
  ])('sends $name to POST', ({ row, sends }) => {
    expect(inputOf({ id: '', personId: '3', isDone: false, repeatLabel: '', ...row })).toEqual(
      sends,
    );
  });

  it.each([
    { name: 'nothing', change: {}, sends: {} },
    { name: 'a move', change: { personId: '2' }, sends: { personId: 2 } },
    { name: 'a day taken away', change: { due: '' }, sends: { clearDue: true } },
  ])('sends $name to PATCH', ({ change, sends }) => {
    expect(rowChangeOf({ ...rowOf(given), ...change }, given)).toEqual(sends);
  });

  it('marks a task ticked this week as done', () => {
    expect(rowOf(task({ doneOn: '2026-12-22' })).isDone).toBe(true);
    expect(rowOf(task()).isDone).toBe(false);
  });
});
