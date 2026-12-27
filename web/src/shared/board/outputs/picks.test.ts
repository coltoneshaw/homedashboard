import { describe, expect, it } from 'vitest';
import type { GoalTypeField } from '@/lib/wire';
import { goalTypeField } from '@/test/wireFixtures';
import { pickFields, pickKeyOf, pickedOf, settlePicks, wholePick } from './picks';
import type { PickFields, Picks } from './picks';

const field = (key: string, kind: GoalTypeField['kind'], isRequired = true): GoalTypeField =>
  goalTypeField({
    key,
    kind,
    label: key,
    help: '',
    isRequired,
  });

const route = field('route', 'one');
const days = field('days', 'many');
const outside = field('outside', 'switch', false);
const offered: PickFields = [route, days, outside];

describe('picks', () => {
  it.each([
    [route, 'one:route'],
    [days, 'many:days'],
    [outside, 'on:outside'],
  ])('holds %o under %s', (each, key) => {
    expect(pickKeyOf(each)).toBe(key);
  });

  it.each<[string, PickFields, object]>([
    ['nothing offered drops every pick', undefined, { title: 'Run' }],
    [
      'an offer keeps its own picks and starts the rest empty',
      offered,
      { title: 'Run', 'one:route': 'loop', 'many:days': [], 'on:outside': false },
    ],
  ])('%s', (_name, fields, settled) => {
    expect(settlePicks({ title: 'Run', 'one:route': 'loop', 'one:gone': 'x' }, fields)).toEqual(
      settled,
    );
  });

  it.each<[string, PickFields, Picks, object | undefined, object | undefined]>([
    ['nothing offered says nothing', undefined, {}, undefined, undefined],
    [
      'an empty answer is left out and the pick is not whole',
      offered,
      { 'one:route': '', 'many:days': [], 'on:outside': false },
      { outside: ['false'] },
      undefined,
    ],
    [
      'every required field answered is a whole pick',
      offered,
      { 'one:route': 'loop', 'many:days': ['mon', 'wed'], 'on:outside': true },
      { route: ['loop'], days: ['mon', 'wed'], outside: ['true'] },
      { route: ['loop'], days: ['mon', 'wed'], outside: ['true'] },
    ],
  ])('%s', (_name, fields, draft, picked, whole) => {
    expect(pickedOf(draft, fields)).toEqual(picked);
    expect(wholePick(draft, fields)).toEqual(whole);
  });

  it.each<
    [
      string,
      Record<string, readonly { value: string; label: string; group: string }[] | 'failed'>,
      string[],
    ]
  >([
    ['lists not back yet say Loading', {}, ['figure', 'figure', 'switch']],
    ['a failed list says so', { route: 'failed', days: [] }, ['figure', 'choices', 'switch']],
    [
      'lists back are a select and choices',
      { route: [{ value: 'loop', label: 'Loop', group: '' }], days: [] },
      ['select', 'choices', 'switch'],
    ],
  ])('%s', (_name, choices, kinds) => {
    expect(pickFields<Picks>(offered, choices).map((each) => each.kind)).toEqual(kinds);
  });

  it('offers no fields when nothing is offered', () => {
    expect(pickFields<Picks>(undefined, {})).toEqual([]);
  });
});
