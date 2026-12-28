import { fireEvent, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { Output, OutputReaders, Schedule, ShowWhen } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  goalUnit,
  offeredOutput,
  outputAsk,
  outputReaders,
  personList,
  showWhen,
} from '@/test/wireFixtures';
import { paintHour, standIns } from './schedule';
import type { BoardTile } from './schedule';
import { ScheduleDialog } from './ScheduleDialog';

const tiles: BoardTile[] = [
  { id: 'leave', name: 'Leave times' },
  { id: 'plan', name: "Tomorrow's plan" },
  { id: 'jobs', name: 'Jobs' },
];

function open(
  properties: {
    schedule?: Schedule;
    showWhen?: ShowWhen;
    kind?: 'tile' | 'view';
    tiles?: BoardTile[];
    outputs?: Output[];
    isOutputsSlow?: boolean;
    readers?: OutputReaders;
  } = {},
) {
  const onSave = vi.fn();
  stubApi({
    'GET /people': () => personList(),
    // A slow server never answers, so the number list is not known yet.
    'GET /outputs': () =>
      properties.isOutputsSlow === true
        ? new Promise<{ outputs: Output[] }>(() => undefined)
        : { outputs: properties.outputs ?? [] },
    'GET /outputs/readers': () =>
      properties.readers ?? outputReaders({ personIds: [1, 2, 3, 4], wall: true }),
  });
  renderUi(
    <ScheduleDialog
      subject="Leave times"
      kind={properties.kind ?? 'tile'}
      selfId="leave"
      tiles={properties.tiles ?? tiles}
      {...(properties.schedule && { schedule: properties.schedule })}
      {...(properties.showWhen && { showWhen: properties.showWhen })}
      onSave={onSave}
      onClose={() => undefined}
    />,
  );
  return onSave;
}

const output = (overrides: Partial<Output>): Output =>
  offeredOutput({
    key: 'fitness.miles',
    module: 'fitness',
    label: 'Miles run',
    blurb: '',
    kind: 'number',
    for: ['people'],
    personIds: [1, 2],
    isParentsOnly: false,
    fields: [],
    unit: goalUnit({ kind: 'distance', label: 'miles', decimals: 2, stepMilli: 10 }),
    shape: 'total',
    windows: ['today', 'week', 'month', 'year'],
    isByDay: true,
    ...overrides,
  });

const stars = output({
  key: 'chores.bank',
  module: 'chores',
  label: 'Stars in the bank',
  for: ['household'],
  unit: goalUnit({ kind: 'count', label: 'stars', decimals: 0, stepMilli: 1000 }),
  windows: [],
});

/**
Picks a number under Only when once GET /outputs has offered it.
*/
async function pickNumber(label: string) {
  const option = await screen.findByRole('option', { name: new RegExp(`: ${label}$`, 'u') });
  await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Only when' }), option);
}

const cell = (name: string) => screen.getByRole('button', { name });

describe('paintHour', () => {
  it.each([
    [[0, 0, 0, 0, 0, 0, 0], 0, 6, true, [64, 0, 0, 0, 0, 0, 0]],
    [[64, 0, 0, 0, 0, 0, 0], 0, 6, false, [0, 0, 0, 0, 0, 0, 0]],
    [[0, 0, 0, 0, 0, 0, 0], 6, 23, true, [0, 0, 0, 0, 0, 0, 1 << 23]],
  ])('%j day %i hour %i on=%s', (hours, day, hour, isOn, expected) => {
    expect(paintHour(hours, day, hour, isOn)).toEqual(expected);
  });
});

describe('standIns', () => {
  it('never offers the tile itself nor one it already stands in for', () => {
    const list: BoardTile[] = [
      ...tiles,
      {
        id: 'night',
        name: 'Night',
        schedule: {
          hours: [1, 1, 1, 1, 1, 1, 1],
          whileOff: 'replace',
          replaceWith: 'leave',
        },
      },
      {
        id: 'miles',
        name: 'Miles',
        showWhen: showWhen({
          ask: outputAsk({ key: 'fitness.miles' }),
          test: 'any',
          whileOff: 'replace',
          replaceWith: 'leave',
        }),
      },
    ];
    expect(standIns('leave', list).map((tile) => tile.id)).toEqual(['plan', 'jobs']);
  });
});

describe('ScheduleDialog', () => {
  it('saves nothing for Always', async () => {
    const onSave = open({
      schedule: { hours: [1, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Always' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({});
  });

  it('paints hours by dragging over squares and saves them', async () => {
    const onSave = open();
    await userEvent.click(screen.getByRole('button', { name: 'Only at set times' }));
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
    fireEvent.pointerDown(cell('Mon 6 AM'));
    fireEvent.pointerUp(cell('Mon 6 AM'));
    expect(cell('Mon 6 AM')).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({
      schedule: {
        hours: [64, 0, 0, 0, 0, 0, 0],
        whileOff: 'closeUp',
      },
    });
  });

  it('paints with the keyboard and clears a painted square', async () => {
    open({ schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' } });
    // The dialog moves focus into itself as it opens; wait for that before taking it.
    await new Promise((resolve) => setTimeout(resolve, 100));
    cell('Tue 6 AM').focus();
    await userEvent.keyboard('{Enter}');
    expect(cell('Tue 6 AM')).toHaveAttribute('aria-pressed', 'true');
    await userEvent.keyboard(' ');
    expect(cell('Tue 6 AM')).toHaveAttribute('aria-pressed', 'false');
  });

  it('lets a finger scroll the grid and turns a square over by a tap, even the last hour', () => {
    const onSave = open({
      schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' },
    });
    const grid = screen.getByRole('group', { name: 'Days and hours it shows' });
    // A touch never starts a drag, so the scroller is free to move under the finger.
    fireEvent.pointerDown(cell('Sun 11 PM'), { pointerType: 'touch' });
    fireEvent.pointerMove(cell('Sun 10 PM'), { pointerType: 'touch' });
    fireEvent.pointerUp(cell('Sun 10 PM'), { pointerType: 'touch' });
    expect(grid.querySelectorAll('[aria-pressed="true"]')).toHaveLength(1);
    fireEvent.click(cell('Sun 11 PM'));
    expect(cell('Sun 11 PM')).toHaveAttribute('aria-pressed', 'true');
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({
      schedule: {
        hours: [64, 0, 0, 0, 0, 0, 1 << 23],
        whileOff: 'closeUp',
      },
    });
  });

  it('opens scrolled to the first painted hour', () => {
    const offset = vi.spyOn(HTMLElement.prototype, 'offsetTop', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return Number(this.dataset['hour'] ?? 0) * 40;
    });
    open({
      schedule: { hours: [0, 0, 0, 0, 0, 0, 1 << 18], whileOff: 'closeUp' },
    });
    const scroller = screen.getByRole('group', {
      name: 'Days and hours it shows',
    }).parentElement;
    expect(scroller?.scrollTop).toBe(18 * 40);
    offset.mockRestore();
  });

  it('paints a whole day, then Clear takes every hour off', async () => {
    open({ schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' } });
    await userEvent.click(screen.getByRole('button', { name: 'Every hour of Wed' }));
    expect(cell('Wed 11 PM')).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(screen.getByRole('button', { name: 'Clear' }));
    expect(cell('Mon 6 AM')).toHaveAttribute('aria-pressed', 'false');
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
  });

  it('does not offer the tile itself to show in its place', async () => {
    const onSave = open({
      schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Another tile shows' }));
    const picker = screen.getByRole('group', {
      name: 'Which tile shows in its place',
    });
    expect(picker).not.toHaveTextContent('Leave times');
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
    await userEvent.click(screen.getByRole('button', { name: "Tomorrow's plan" }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({
      schedule: {
        hours: [64, 0, 0, 0, 0, 0, 0],
        whileOff: 'replace',
        replaceWith: 'plan',
      },
    });
  });

  it('a whole view has only hours', async () => {
    const onSave = open({
      kind: 'view',
      schedule: { hours: [64, 0, 0, 0, 0, 0, 0] },
    });
    expect(screen.queryByText('When it is off')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({ schedule: { hours: [64, 0, 0, 0, 0, 0, 0] } });
  });
  it('shows only while a number is over an amount', async () => {
    const onSave = open({ outputs: [output({}), stars] });
    expect(screen.getByText('It shows all day, every day.')).toBeInTheDocument();
    await pickNumber('Miles run');
    expect(screen.queryByText('It shows all day, every day.')).toBeNull();
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Whose' }), 'Jo');
    await userEvent.click(screen.getByRole('button', { name: 'Is over' }));
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
    await userEvent.type(screen.getByRole('textbox', { name: 'Amount in miles' }), '5');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({
      showWhen: {
        ask: { key: 'fitness.miles', personId: 2, window: 'week' },
        test: 'over',
        valueMilli: 5000,
        whileOff: 'closeUp',
      },
    });
  });

  it.each<{ name: string; of: Output; whose: string[] | null }>([
    { name: 'a number of the household', of: stars, whose: null },
    {
      name: 'a number of the household or one of the family',
      of: output({ for: ['household', 'people'], personIds: [2] }),
      whose: ['Everyone', 'Jo'],
    },
    { name: 'a number of the family', of: output({}), whose: ['Alex', 'Jo'] },
  ])('asks whose only for the people $name may be read for', async ({ of, whose }) => {
    open({ outputs: [of] });
    await pickNumber(of.label);
    const picker = screen.queryByRole('combobox', { name: 'Whose' });
    expect(
      picker &&
        within(picker)
          .getAllByRole('option')
          .map((option) => option.textContent),
    ).toEqual(whose);
  });

  it.each<{ name: string; readers: OutputReaders; line: string | null }>([
    {
      name: 'everyone may see it',
      readers: outputReaders({ personIds: [1, 2, 3, 4], wall: true }),
      line: null,
    },
    {
      name: 'some of the family may not',
      readers: outputReaders({ personIds: [1, 4], wall: true }),
      line: 'Not shown to Jo and Fi',
    },
    {
      name: 'the wall may not',
      readers: outputReaders({ personIds: [1, 2, 3, 4], wall: false }),
      line: 'Not shown to the wall with nobody signed in',
    },
    {
      name: 'one person and the wall may not',
      readers: outputReaders({ personIds: [1, 3, 4], wall: false }),
      line: 'Not shown to Jo and the wall with nobody signed in',
    },
  ])('says who will not see the tile when $name', async ({ readers, line }) => {
    open({ outputs: [output({})], readers });
    await pickNumber('Miles run');
    if (line === null) {
      await screen.findByRole('combobox', { name: 'Whose' });
      expect(screen.queryByText(/^Not shown to/u)).toBeNull();
    } else {
      expect(await screen.findByText(line)).toBeInTheDocument();
    }
  });

  it('keeps one answer for when it is off, for its times and its number', async () => {
    const when = showWhen({
      ask: outputAsk({ key: 'chores.bank' }),
      test: 'attention',
      whileOff: 'replace',
      replaceWith: 'plan',
    });
    const onSave = open({
      outputs: [stars],
      schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'replace', replaceWith: 'plan' },
      showWhen: when,
    });
    expect(await screen.findByRole('combobox', { name: 'Only when' })).toHaveValue('chores.bank');
    expect(screen.getAllByText('When it is off')).toHaveLength(1);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({
      schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'replace', replaceWith: 'plan' },
      showWhen: when,
    });
  });

  it('keeps a number that is no longer offered until it is changed', async () => {
    const onSave = open({
      showWhen: showWhen({
        ask: outputAsk({ key: 'gone.away' }),
        test: 'any',
        whileOff: 'closeUp',
      }),
    });
    expect(await screen.findByText('This number is no longer offered.')).toBeInTheDocument();
    await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Only when' }), 'No number');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({});
  });

  it('keeps a saved number and says nothing while GET /outputs has not answered', async () => {
    const when = showWhen({ ask: outputAsk({ key: 'gone.away' }) });
    const onSave = open({ showWhen: when, isOutputsSlow: true });
    expect(await screen.findByRole('combobox', { name: 'Only when' })).toHaveValue('gone.away');
    expect(screen.queryByText('This number is no longer offered.')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({ showWhen: when });
  });

  it('a whole view is never shown only when', () => {
    open({ kind: 'view', outputs: [stars] });
    expect(screen.queryByRole('combobox', { name: 'Only when' })).toBeNull();
  });
});
