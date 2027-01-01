import { describe, expect, it } from 'vitest';
import { project } from '@/test/wireFixtures';
import { dayChangeOf } from './projectDay';

const onDay = project({ day: '2027-02-06', dayLabel: 'On', startTime: '18:00', endTime: '21:00' });
const doneBy = project({ day: '2027-03-01', dayLabel: 'Done by' });
const noDay = project();
delete noDay.day;
delete noDay.dayLabel;

describe('what the Day dialog sends', () => {
  it.each([
    {
      name: 'nothing when nothing changed',
      was: onDay,
      draft: { day: '2027-02-06', start: '18:00', end: '21:00' },
      sent: undefined,
    },
    {
      name: 'the new day alone when only the day moves',
      was: onDay,
      draft: { day: '2027-02-13', start: '18:00', end: '21:00' },
      sent: { day: '2027-02-13' },
    },
    {
      name: 'new hours',
      was: onDay,
      draft: { day: '2027-02-06', start: '17:00', end: '20:00' },
      sent: { startTime: '17:00', endTime: '20:00' },
    },
    {
      name: 'the whole day when the hours are cleared',
      was: onDay,
      draft: { day: '2027-02-06', start: '', end: '' },
      sent: { clearTime: true },
    },
    {
      name: 'clearDay alone when the day is cleared',
      was: onDay,
      draft: { day: '', start: '18:00', end: '21:00' },
      sent: { clearDay: true },
    },
    {
      name: 'a day to a project with none',
      was: noDay,
      draft: { day: '2027-04-10', start: '', end: '' },
      sent: { day: '2027-04-10' },
    },
    {
      name: 'a day and hours to a project with none',
      was: noDay,
      draft: { day: '2027-04-10', start: '10:00', end: '12:00' },
      sent: { day: '2027-04-10', startTime: '10:00', endTime: '12:00' },
    },
    {
      name: 'nothing when a project with no day stays so',
      was: noDay,
      draft: { day: '', start: '', end: '' },
      sent: undefined,
    },
    {
      name: 'no hours for a project done by its day',
      was: doneBy,
      draft: { day: '2027-03-08', start: '10:00', end: '12:00' },
      sent: { day: '2027-03-08' },
    },
  ])('$name', ({ was, draft, sent }) => {
    expect(dayChangeOf(was, draft)).toEqual(sent);
  });
});
