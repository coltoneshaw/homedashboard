import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { BoardItem, GoalUnit, Output, OutputAsk, OutputField } from '@/lib/wire';
import { everySize, Text, writeNumber } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  board,
  goalChoice,
  goalUnit,
  offeredOutput,
  outputAnswer,
  outputAsk,
  outputField,
  personList,
  session,
} from '@/test/wireFixtures';
import { BoardPage } from './BoardPage';
import { defineModule } from './module';
import type { MetricReading } from './metric';
import { defineReadyTile, readyTileProblems } from './readyTile';
import type { ReadySample, ReadyTile } from './readyTile';
import { RegistryProvider } from './RegistryProvider';
import { useFollowed } from './useFollowed';
import { defineWidget } from './widget';
import { WidgetTile } from './WidgetTile';

const number = defineWidget({
  id: 'numbers.number',
  name: 'A number',
  sizes: everySize('1x1'),
  isRepeatable: true,
  fields: [{ key: 'follow', label: 'Linked to', kind: 'follow' }],
  parse: (raw) => raw,
  Component: ({ settings }) => <FollowedNumber settings={settings} />,
});

/**
A reading as the test tile writes it: "$4,250", "74% of the way".
*/
function written(reading: MetricReading): string {
  const { big, small } = writeNumber(reading);
  return `${big} ${small}`.trim();
}

/**
The number a tile is linked to, as it draws it: "$4,250", or "Not linked".
*/
function FollowedNumber({ settings }: { settings: unknown }) {
  const follow =
    typeof settings === 'object' && settings !== null && 'follow' in settings
      ? (settings.follow as OutputAsk)
      : '';
  const followed = useFollowed(follow);
  return (
    <WidgetTile label="Number">
      <Text>{followed.state === 'ready' ? written(followed.metric.reading) : 'Not linked'}</Text>
    </WidgetTile>
  );
}

const miles = defineReadyTile({
  id: 'running.miles-week',
  name: 'Miles this week',
  widget: 'numbers.number',
  size: '1x1',
  settings: { title: 'Miles this week' },
  follows: { field: 'follow', ask: outputAsk({ key: 'running.miles', window: 'week' }) },
  isPersonal: true,
});

const saved = defineReadyTile({
  id: 'running.saved',
  name: 'Saved up',
  widget: 'numbers.number',
  size: '1x1',
  settings: { title: '' },
  follows: { field: 'follow', ask: outputAsk({ key: 'running.pots' }) },
  asks: { field: 'pot', question: 'Which pot?', tags: ['pot'] },
  preview: { title: '' },
  sample: { value: 4250 },
});

const numbers = defineModule({ id: 'numbers', name: 'Numbers', widgets: [number] });
const running = defineModule({ id: 'running', name: 'Running', readyTiles: [miles, saved] });

const output: Output = offeredOutput({
  key: 'running.miles',
  module: 'running',
  label: 'Miles run',
  blurb: '',
  kind: 'number',
  for: ['people'],
  isParentsOnly: false,
  fields: [],
  unit: goalUnit({ kind: 'distance', label: 'miles', decimals: 2, stepMilli: 10 }),
  shape: 'total',
  windows: ['week'],
  isByDay: false,
  personIds: [1, 2],
});

const potField: OutputField = outputField({
  key: 'pot',
  label: 'Pot',
  help: '',
  kind: 'one',
  isRequired: true,
  choices: [
    goalChoice({ value: 'p1', label: 'Shoes', group: 'Gear', tag: 'pot' }),
    goalChoice({ value: 'p2', label: 'Race fees', group: 'Gear', tag: 'pot' }),
    goalChoice({ value: 'p3', label: 'Snacks', group: 'Food', tag: 'limit' }),
    goalChoice({ value: 'p4', label: 'Camp', group: 'Trips', tag: 'pot' }),
  ],
});

const pots: Output = {
  ...output,
  key: 'running.pots',
  label: 'A pot',
  for: ['household'],
  fields: [potField],
};

/**
The server for one board, offering the outputs named; every
`PUT /boards/{key}` it is sent is kept.
*/
function serve(offered: readonly Output[]) {
  const puts: BoardItem[][] = [];
  let board = { key: 'sample', isArranged: false, canArrange: true, isLocked: false, items: [] };
  stubApi({
    'GET /session': () => session(),
    'GET /people': () => personList(),
    'GET /outputs': () => ({ outputs: [...offered] }),
    'GET /boards/{key}': () => board,
    'PUT /boards/{key}': ({ body }) => {
      puts.push(body.items);
      board = { ...board, isArranged: true, items: [] };
      return { ...board, items: body.items };
    },
  });
  return puts;
}

async function openGallery(personId?: number) {
  renderUi(
    <RegistryProvider modules={[numbers, running]}>
      <BoardPage
        board="sample"
        title="Sample"
        defaults={[]}
        {...(personId !== undefined && { personId })}
      />
    </RegistryProvider>,
  );
  await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
  await userEvent.click(await screen.findByRole('button', { name: 'Add a tile' }));
  return screen.findByRole('dialog', { name: 'Add a tile' });
}

const added = (put: BoardItem[] | undefined) => put?.find((item) => item.id === 'numbers.number:1');

describe('ready tiles in the gallery', () => {
  it('asks which of you and adds the number for the one picked', async () => {
    const puts = serve([output]);
    const gallery = await openGallery();
    expect(await within(gallery).findByRole('heading', { name: 'Running' })).toBeVisible();
    await userEvent.click(
      within(gallery).getByRole('button', { name: 'Put Miles this week on this page' }),
    );
    const who = await screen.findByRole('dialog', { name: 'Which of you?' });
    expect(within(who).getAllByRole('button', { name: /Alex|Jo|Fi|Wren/ })).toHaveLength(2);
    expect(within(who).queryByRole('button', { name: /Fi|Wren/ })).not.toBeInTheDocument();
    await userEvent.click(within(who).getByRole('button', { name: /Jo/ }));
    await waitFor(() => {
      expect(puts).toHaveLength(1);
    });
    expect(added(puts[0])?.settings).toEqual({
      title: 'Miles this week',
      follow: { key: 'running.miles', window: 'week', personId: 2 },
    });
  });

  it('adds it for the person whose board it is without asking', async () => {
    const puts = serve([output]);
    const gallery = await openGallery(2);
    await userEvent.click(
      await within(gallery).findByRole('button', { name: 'Put Miles this week on this page' }),
    );
    await waitFor(() => {
      expect(puts).toHaveLength(1);
    });
    expect(screen.queryByRole('dialog', { name: 'Which of you?' })).not.toBeInTheDocument();
    expect(added(puts[0])?.settings).toEqual({
      title: 'Miles this week',
      follow: { key: 'running.miles', window: 'week', personId: 2 },
    });
  });

  it.each<{ name: string; unit: GoalUnit; sample: ReadySample; shows: string }>([
    {
      name: 'money',
      unit: goalUnit({ kind: 'money', label: 'dollars', decimals: 0, stepMilli: 1000 }),
      sample: { value: 4250 },
      shows: '$4,250',
    },
    {
      name: 'a share',
      unit: goalUnit({ kind: 'percent', label: 'percent', decimals: 0, stepMilli: 1000 }),
      sample: { value: 74, words: 'of the way' },
      shows: '74% of the way',
    },
  ])(
    'draws a made-up $name answer exactly as the linked tile draws a real one',
    async ({ unit, sample, shows }) => {
      const tile = defineReadyTile({ ...saved, preview: { title: '' }, sample });
      const module = defineModule({ id: 'running', name: 'Running', readyTiles: [tile] });
      const offered = { ...pots, unit };
      const placed = { id: 'numbers.number:1', widget: 'numbers.number', size: '1x1' };
      const real = outputAnswer({ key: offered.key, unit, valueMilli: sample.value * 1000 });
      const page = () => (
        <RegistryProvider modules={[numbers, module]}>
          <BoardPage board="sample" title="Sample" defaults={[]} />
        </RegistryProvider>
      );
      serve([offered]);
      const card = renderUi(page());
      await userEvent.click(await screen.findByRole('button', { name: 'Arrange' }));
      await userEvent.click(await screen.findByRole('button', { name: 'Add a tile' }));
      const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
      expect(await within(gallery).findByText(shows)).toBeVisible();
      card.unmount();
      stubApi({
        'GET /session': () => session(),
        'GET /people': () => personList(),
        'GET /outputs/read': () => ({ answers: [{ ...real, words: sample.words ?? '' }] }),
        'GET /boards/{key}': () =>
          board({
            key: 'sample',
            isArranged: true,
            canArrange: true,
            isLocked: false,
            items: [{ ...placed, settings: { follow: tile.follows.ask } }],
          }),
      });
      renderUi(page());
      expect(await screen.findByText(shows)).toBeVisible();
    },
  );

  it.each([
    { name: 'a reader the server does not offer its number', offered: [], personId: undefined },
    {
      name: 'nobody it may be read for',
      offered: [{ ...output, personIds: [] }],
      personId: undefined,
    },
    { name: 'a board of someone it may not be read for', offered: [output], personId: 3 },
  ])('is not offered to $name', async ({ offered, personId }) => {
    serve(offered);
    const gallery = await openGallery(personId);
    expect(await within(gallery).findByRole('heading', { name: 'Numbers' })).toBeVisible();
    expect(within(gallery).queryByText('Miles this week')).not.toBeInTheDocument();
    expect(within(gallery).queryByRole('heading', { name: 'Running' })).not.toBeInTheDocument();
  });
});

const once = defineWidget({
  id: 'numbers.once',
  name: 'Once',
  sizes: ['1x1'],
  fields: [{ key: 'follow', label: 'Linked to', kind: 'follow' }],
  parse: (raw) => raw,
  Component: () => (
    <WidgetTile label="Once">
      <Text>Once</Text>
    </WidgetTile>
  ),
});

const tile = (overrides: Partial<ReadyTile>): ReadyTile => ({ ...miles, ...overrides });

describe('readyTileProblems', () => {
  it.each([
    { name: 'a sound tile', given: tile({}), problems: [] },
    {
      name: 'an id of another module',
      given: tile({ id: 'numbers.miles' }),
      problems: ['The ready tile "numbers.miles" is not named after its module "running"'],
    },
    {
      name: 'a widget nobody brings',
      given: tile({ widget: 'gone.number' }),
      problems: ['The ready tile "running.miles-week" is a "gone.number", which no module brings'],
    },
    {
      name: 'a widget that goes on once',
      given: tile({ widget: 'numbers.once' }),
      problems: [
        'The ready tile "running.miles-week" is a "numbers.once", which goes on a board only once',
      ],
    },
    {
      name: 'a size the widget does not allow',
      given: tile({ widget: 'numbers.once', size: '2x2' }),
      problems: [
        'The ready tile "running.miles-week" is a "numbers.once", which goes on a board only once',
        'The ready tile "running.miles-week" is a "numbers.once" at 2x2, which it does not allow',
      ],
    },
    {
      name: 'a field that does not follow',
      given: tile({ follows: { field: 'title', ask: outputAsk({ key: 'running.miles' }) } }),
      problems: [
        'The ready tile "running.miles-week" follows into "title", which is not a follow field of its widget',
      ],
    },
    {
      name: "a choice asked of a person's number",
      given: tile({ asks: { field: 'pot', question: 'Which pot?' } }),
      problems: [
        'The ready tile "running.miles-week" asks for a choice and which of you, and may ask only one',
      ],
    },
  ])('finds $name', ({ given, problems }) => {
    const modules = [
      defineModule({ id: 'numbers', name: 'Numbers', widgets: [number, once] }),
      defineModule({ id: 'running', name: 'Running', readyTiles: [given] }),
    ];
    expect(readyTileProblems(modules)).toEqual(problems);
  });
});

describe('a ready tile that asks for a choice', () => {
  it('asks which, from the choices the server sent with its tag, and adds that one', async () => {
    const puts = serve([pots]);
    const gallery = await openGallery();
    await userEvent.click(
      await within(gallery).findByRole('button', { name: 'Put Saved up on this page' }),
    );
    const which = await screen.findByRole('dialog', { name: 'Which pot?' });
    expect(
      within(which)
        .getAllByRole('button')
        .map((button) => button.textContent),
    ).toEqual(expect.arrayContaining(['Shoes', 'Race fees', 'Camp']));
    expect(within(which).queryByRole('button', { name: 'Snacks' })).not.toBeInTheDocument();
    expect(within(which).getByRole('heading', { name: 'Gear' })).toBeVisible();
    expect(within(which).queryByRole('heading', { name: 'Food' })).not.toBeInTheDocument();
    await userEvent.click(within(which).getByRole('button', { name: 'Camp' }));
    await waitFor(() => {
      expect(puts).toHaveLength(1);
    });
    expect(added(puts[0])?.settings).toEqual({
      title: '',
      follow: { key: 'running.pots', picked: { pot: ['p4'] } },
    });
  });

  it.each([
    { name: 'a reader the server does not send its number', offered: [] },
    { name: 'no choices sent', offered: [{ ...pots, fields: [{ ...potField, choices: [] }] }] },
    {
      name: 'no choice with its tag',
      offered: [{ ...pots, fields: [{ ...potField, choices: potField.choices.slice(2, 3) }] }],
    },
    { name: 'its field not sent', offered: [{ ...pots, fields: [] }] },
  ])('is not offered with $name', async ({ offered }) => {
    serve([output, ...offered]);
    const gallery = await openGallery();
    expect(await within(gallery).findByText('Miles this week')).toBeVisible();
    expect(within(gallery).queryByText('Saved up')).not.toBeInTheDocument();
  });
});
