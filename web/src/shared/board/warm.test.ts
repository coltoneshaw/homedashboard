import { QueryClient } from '@tanstack/react-query';
import { describe, expect, it } from 'vitest';
import { nextReaderTurn, readerTurn } from '@/lib/readerTurn';
import { refuse, stubApi } from '@/test/stubApi';
import { dropWhatTheyWereSent } from './forget';
import type { Now } from './useNow';
import { warmBoard } from './warm';
import { defineWidget, noSettings, tileRead } from './widget';
import type { TileRead } from './widget';

const now: Now = {
  today: '2026-12-14',
  date: 'Monday, December 14',
  time: '10:05',
  period: 'am',
  minutes: 605,
  timezone: 'America/Chicago',
  isSample: false,
  at: 0,
};

/**
A read that answers when the test lets it, and counts how many are on their way.
*/
function reads(count: number) {
  const state = { onTheirWay: 0, most: 0, done: 0, letGo: [] as (() => void)[] };
  const made: TileRead[] = Array.from({ length: count }, (_, at) =>
    tileRead({
      queryKey: ['test', 'read', at],
      queryFn: () => {
        state.onTheirWay += 1;
        state.most = Math.max(state.most, state.onTheirWay);
        return new Promise<string>((resolve) => {
          state.letGo.push(() => {
            state.onTheirWay -= 1;
            state.done += 1;
            resolve(`answer ${String(at)}`);
          });
        });
      },
    }),
  );
  return { state, made };
}

function boardOf(made: readonly TileRead[], isParentsOnly = false) {
  const tile = defineWidget({
    id: 'test.tile',
    name: 'Test',
    sizes: ['1x1'],
    parse: noSettings,
    isParentsOnly,
    reads: () => made,
    Component: () => null,
  });
  return {
    board: {
      to: '/test',
      key: 'test',
      defaults: [{ id: 't', widget: 'test.tile', size: '1x1' as const }],
    },
    widget: (id: string) => (id === tile.id ? tile : undefined),
  };
}

async function settle(state: { letGo: (() => void)[] }) {
  for (let round = 0; round < 20; round += 1) {
    await new Promise((resolve) => {
      setTimeout(resolve, 0);
    });
    for (const go of state.letGo.splice(0)) go();
  }
}

describe('warming a board', () => {
  it('asks its arrangement, then each read, at most two at a time', async () => {
    stubApi({ 'GET /boards/{key}': () => refuse(404, 'Nobody has arranged this board.') });
    const client = new QueryClient();
    const { state, made } = reads(5);
    const { board, widget } = boardOf(made);
    const warming = warmBoard(client, board, {
      widget,
      now,
      isParent: false,
      turn: readerTurn(client),
    });
    await settle(state);
    await warming;
    expect(state.done).toBe(5);
    expect(state.most).toBe(2);
    expect(client.getQueryData(['test', 'read', 4])).toBe('answer 4');
  });

  it.each([
    { who: 'a parent', isParent: true, asked: 1 },
    { who: 'a kid', isParent: false, asked: 0 },
  ])('asks a parents-only tile for $who: $asked', async ({ isParent, asked }) => {
    stubApi({ 'GET /boards/{key}': () => refuse(404, 'Nobody has arranged this board.') });
    const client = new QueryClient();
    const { state, made } = reads(1);
    const { board, widget } = boardOf(made, true);
    const warming = warmBoard(client, board, { widget, now, isParent, turn: readerTurn(client) });
    await settle(state);
    await warming;
    expect(state.done).toBe(asked);
  });

  it('starts nothing once someone else is the reader', async () => {
    stubApi({ 'GET /boards/{key}': () => refuse(404, 'Nobody has arranged this board.') });
    const client = new QueryClient();
    const { state, made } = reads(5);
    const { board, widget } = boardOf(made);
    const warming = warmBoard(client, board, {
      widget,
      now,
      isParent: false,
      turn: readerTurn(client),
    });
    // Two are on their way when the reader changes.
    while (state.onTheirWay < 2) {
      await new Promise((resolve) => {
        setTimeout(resolve, 0);
      });
    }
    nextReaderTurn(client);
    await settle(state);
    await warming;
    expect(state.done).toBe(2);
  });

  it('never keeps an answer asked as one reader once another is here', async () => {
    stubApi({ 'GET /boards/{key}': () => refuse(404, 'Nobody has arranged this board.') });
    const client = new QueryClient();
    const { state, made } = reads(2);
    const { board, widget } = boardOf(made);
    const warming = warmBoard(client, board, {
      widget,
      now,
      isParent: true,
      turn: readerTurn(client),
    });
    while (state.onTheirWay < 2) {
      await new Promise((resolve) => {
        setTimeout(resolve, 0);
      });
    }
    // A kid signs in while the parent's reads are on their way.
    dropWhatTheyWereSent(client, '3:kid', { refetch: false });
    await settle(state);
    await warming;
    expect(client.getQueryData(['test', 'read', 0])).toBeUndefined();
    expect(client.getQueryData(['test', 'read', 1])).toBeUndefined();
  });
});
