import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router';
import { beforeEach, describe, expect, it } from 'vitest';
import { everyday, Text, ThemedMantine } from '@/shared/ds';
import { refuse, stubApi } from '@/test/renderUi';
import {
  board,
  connectionState,
  goalUnit,
  moduleList,
  offeredOutput,
  session,
} from '@/test/wireFixtures';
import type { ConnectionState, Output, Session } from '@/lib/wire';
import { Board } from './Board';
import { BoardPage } from './BoardPage';
import { useBoardLayout } from './boardStore';
import { defineModule } from './module';
import { RegistryProvider } from './RegistryProvider';
import { ArrangeButton } from './ArrangeButton';
import { defineWidget, noSettings } from './widget';
import type { Placement } from './widget';
import { WidgetTile } from './WidgetTile';

const budget = defineWidget({
  id: 'bank.budget',
  name: 'The budget',
  sizes: ['1x1'],
  needs: ['ynab', 'actual'],
  parse: noSettings,
  Component: () => (
    <WidgetTile label="Budget">
      <Text>Budget tile</Text>
    </WidgetTile>
  ),
});

const clock = defineWidget({
  id: 'bank.clock',
  name: 'The clock',
  sizes: ['1x1'],
  parse: noSettings,
  Component: () => (
    <WidgetTile label="Clock">
      <Text>Clock tile</Text>
    </WidgetTile>
  ),
});

const bank = defineModule({ id: 'bank', name: 'Bank', widgets: [budget, clock] });

const clockAt: Placement = { id: 'bank.clock', widget: 'bank.clock', size: '1x1' };
const budgetAt: Placement = { id: 'bank.budget', widget: 'bank.budget', size: '1x1' };
const both: readonly Placement[] = [clockAt, budgetAt];
const onlyClock: readonly Placement[] = [clockAt];
const onlyBudget: readonly Placement[] = [budgetAt];

function connection(
  key: string,
  name: string,
  state: ConnectionState['state'],
  isSample = false,
): ConnectionState {
  return connectionState({ key, name, state, sample: isSample });
}

const server: { states: ConnectionState[]; who: Session } = { states: [], who: session() };

function Page({ defaults }: { defaults: readonly Placement[] }) {
  const layout = useBoardLayout('bank', { defaults });
  return (
    <>
      <ArrangeButton isArranging onChange={() => undefined} layout={layout} />
      <Board layout={layout} />
    </>
  );
}

function BankPage({ defaults }: { defaults: readonly Placement[] }) {
  return <BoardPage board="bank" defaults={defaults} title="Bank" />;
}

function show(defaults: readonly Placement[], Shown = Page) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <ThemedMantine surface={everyday}>
        <RegistryProvider modules={[bank]}>
          <MemoryRouter>
            <Shown defaults={defaults} />
          </MemoryRouter>
        </RegistryProvider>
      </ThemedMantine>
    </QueryClientProvider>,
  );
  return client;
}

describe('widgets of a connection that is off', () => {
  beforeEach(() => {
    localStorage.clear();
    server.states = [];
    server.who = session();
    stubApi({
      'GET /boards/{key}': () => board({ canArrange: true }),
      'GET /integrations/states': () => ({ states: server.states }),
      'GET /modules': () => moduleList({ widgets: ['bank.budget', 'bank.clock'] }),
      'GET /session': () => server.who,
    });
  });

  it('are left off the wall and out of the gallery, and come back in place when it turns on', async () => {
    server.states = [
      connection('ynab', 'YNAB', 'needs_connecting'),
      connection('actual', 'Actual Budget', 'planned'),
    ];
    const client = show(onlyClock);
    expect(await screen.findByText('Clock tile')).toBeInTheDocument();
    expect(screen.queryByText('Budget tile')).not.toBeInTheDocument();
    await userEvent.click(await screen.findByRole('button', { name: 'Add a tile' }));
    await screen.findByRole('dialog', { name: 'Add a widget' });
    expect(
      screen.queryByRole('button', { name: 'Put The budget on this page' }),
    ).not.toBeInTheDocument();
    await userEvent.keyboard('{Escape}');

    server.states = [
      connection('ynab', 'YNAB', 'connected'),
      connection('actual', 'Actual Budget', 'planned'),
    ];
    await act(() => client.invalidateQueries({ queryKey: ['integrations'] }));
    await userEvent.click(await screen.findByRole('button', { name: 'Add a tile' }));
    expect(
      await screen.findByRole('button', { name: 'Put The budget on this page' }),
    ).toBeInTheDocument();
  });

  it('stay, for a connection that is on but failing', async () => {
    server.states = [connection('ynab', 'YNAB', 'failing')];
    show(both);
    expect(await screen.findByText('Budget tile')).toBeInTheDocument();
  });

  it('show when any one of several connections is on', async () => {
    server.states = [
      connection('ynab', 'YNAB', 'needs_setup'),
      connection('actual', 'Actual Budget', 'connected'),
    ];
    show(both);
    expect(await screen.findByText('Budget tile')).toBeInTheDocument();
  });

  it('leave a parent a page notice with the way to Connections when every tile is hidden', async () => {
    server.who = session({ canAdmin: true, kind: 'pin' });
    server.states = [
      connection('ynab', 'YNAB', 'needs_setup'),
      connection('actual', 'Actual Budget', 'planned'),
    ];
    show(onlyBudget);
    expect(await screen.findByText('Nothing to show here yet')).toBeInTheDocument();
    const detail = await screen.findByText(/Connect YNAB in Admin/);
    expect(detail).toBeInTheDocument();
    expect(detail).not.toHaveTextContent('Actual Budget');
    await userEvent.click(await screen.findByRole('button', { name: 'Open Connections' }));
  });

  it('leave anyone else a notice with no action and no names', async () => {
    server.states = [connection('ynab', 'YNAB', 'needs_setup')];
    show(onlyBudget);
    expect(await screen.findByText('Nothing to show here yet')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Open Connections' })).not.toBeInTheDocument();
    expect(screen.queryByText(/YNAB/)).not.toBeInTheDocument();
  });

  it('stay while the connection holds only seeded rows', async () => {
    server.states = [
      connection('ynab', 'YNAB', 'needs_connecting', true),
      connection('actual', 'Actual Budget', 'planned'),
    ];
    show(both, BankPage);
    expect(await screen.findByText('Budget tile')).toBeInTheDocument();
    expect(screen.queryByText('Nothing to show here yet')).not.toBeInTheDocument();
    expect(screen.queryByText('This is sample content')).not.toBeInTheDocument();
  });

  it('go again once a real account is connected', async () => {
    server.states = [connection('ynab', 'YNAB', 'connected', false)];
    show(both, BankPage);
    expect(await screen.findByText('Budget tile')).toBeInTheDocument();
    expect(screen.queryByText('This is sample content')).not.toBeInTheDocument();
  });

  it('draw no notice while any tile is still shown', async () => {
    server.states = [connection('ynab', 'YNAB', 'needs_setup')];
    show(both);
    expect(await screen.findByText('Clock tile')).toBeInTheDocument();
    expect(screen.queryByText('Nothing to show here yet')).not.toBeInTheDocument();
  });
});

const miles = defineWidget({
  id: 'bank.miles',
  name: 'Miles',
  sizes: ['1x1'],
  needsOutputs: ['fitness.miles'],
  parse: noSettings,
  Component: () => (
    <WidgetTile label="Miles">
      <Text>Miles tile</Text>
    </WidgetTile>
  ),
});

// A server that never answers, for a list that has not come yet.
const never = new Promise<{ outputs: Output[] }>(() => undefined);

/**
GET /outputs offering these keys, each a number for one of the family.
*/
function offering(keys: readonly string[]) {
  return () =>
    Promise.resolve({
      outputs: keys.map((key): Output =>
        offeredOutput({
          key,
          module: 'fitness',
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
        }),
      ),
    });
}

const running = defineModule({ id: 'bank', name: 'Bank', widgets: [miles, clock] });

function showRunning() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <ThemedMantine surface={everyday}>
        <RegistryProvider modules={[running]}>
          <MemoryRouter>
            <Page defaults={[clockAt, { id: 'bank.miles', widget: 'bank.miles', size: '1x1' }]} />
          </MemoryRouter>
        </RegistryProvider>
      </ThemedMantine>
    </QueryClientProvider>,
  );
}

describe('widgets that read an output', () => {
  beforeEach(() => {
    localStorage.clear();
    server.who = session();
  });

  it.each<{
    name: string;
    outputs: () => Promise<{ outputs: Output[] }> | Response;
    isShown: boolean;
  }>([
    {
      name: 'shows while its output is offered',
      outputs: offering(['fitness.miles']),
      isShown: true,
    },
    { name: 'is left out when its output is not offered', outputs: offering([]), isShown: false },
    { name: 'stays while the list has not answered', outputs: () => never, isShown: true },
    { name: 'stays when the list fails', outputs: () => refuse(500, 'Down'), isShown: true },
  ])('$name', async ({ outputs, isShown }) => {
    stubApi({
      'GET /boards/{key}': () => board({ canArrange: true }),
      'GET /integrations/states': () => ({ states: [] }),
      'GET /modules': () => moduleList({ widgets: ['bank.miles', 'bank.clock'] }),
      'GET /session': () => server.who,
      'GET /outputs': outputs,
    });
    showRunning();
    expect(await screen.findByText('Clock tile')).toBeInTheDocument();
    if (isShown) expect(await screen.findByText('Miles tile')).toBeInTheDocument();
    else
      await waitFor(() => {
        expect(screen.queryByText('Miles tile')).not.toBeInTheDocument();
      });
  });
});
