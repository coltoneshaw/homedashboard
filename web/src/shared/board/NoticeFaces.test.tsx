import { screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { qk } from '@/lib/queryKeys';
import type { Notice } from '@/lib/wire';
import { renderUi, stubApi } from '@/test/renderUi';
import { notice, person } from '@/test/wireFixtures';
import { AlertHost } from './AlertHost';
import { NoticeFaces } from './NoticeFaces';

const family = [
  person({ id: 1, name: 'Alex', color: '#9ec9ff', role: 'parent' }),
  person({ id: 2, name: 'Jo', color: '#ffb3d4', role: 'parent' }),
  person({ id: 3, name: 'Fi', color: '#9be7b8', role: 'kid' }),
  person({ id: 4, name: 'Wren', color: '#cbb8ff', role: 'kid' }),
  person({ id: 5, name: 'Sam', color: '#ffd59e', role: 'kid' }),
];

describe("a notice's faces", () => {
  it.each([
    {
      name: 'every person it names',
      ids: [3, 4],
      label: 'For Fi and Wren',
      faces: ['F', 'W'],
      more: null,
    },
    {
      name: 'only people the family holds',
      ids: [3, 99, 4],
      label: 'For Fi and Wren',
      faces: ['F', 'W'],
      more: null,
    },
    {
      name: 'the first three and +N for the rest',
      ids: [1, 2, 3, 4, 5],
      label: 'For Alex, Jo, Fi, Wren, and Sam',
      faces: ['A', 'J', 'F'],
      more: '+2',
    },
  ])('draws $name', async ({ ids, label, faces, more }) => {
    stubApi({ 'GET /people': () => ({ people: family }) });
    renderUi(<NoticeFaces personIds={ids} />);
    const group = within(await screen.findByRole('group', { name: label }));
    for (const face of faces) expect(group.getByText(face)).toBeVisible();
    expect(group.queryAllByText(/^[A-Z]$/)).toHaveLength(faces.length);
    expect(group.queryByText(/^\+\d+$/)?.textContent ?? null).toBe(more);
  });

  it.each([
    { name: 'no list', ids: undefined },
    { name: 'an empty list', ids: [] },
    { name: 'only ids the family does not hold', ids: [98, 99] },
  ])('draws nothing for $name', async ({ ids }) => {
    stubApi({ 'GET /people': () => ({ people: family }) });
    const { client } = renderUi(<NoticeFaces personIds={ids} />);
    // The family has answered, so nothing drawn is nothing to draw.
    await waitFor(() => {
      expect(client.getQueryData(qk.people.list())).toBeDefined();
    });
    expect(screen.queryByRole('group')).toBeNull();
  });
});

const forKids: Notice = notice({
  id: 9,
  type: 'chores.late',
  module: 'chores',
  subject: '',
  // The wall shows an event as a card; a standing notice it leaves to the tiles.
  kind: 'event',
  level: 'attention',
  title: 'Jobs are late',
  detail: '',
  count: 1,
  personIds: [3, 4],
  createdAt: '2026-12-14T08:00:00Z',
});

describe('the wall', () => {
  it('shows whose a notice is beside it', async () => {
    stubApi({
      'GET /people': () => ({ people: family }),
      'GET /notices': () => ({ notices: [forKids] }),
    });
    renderUi(<AlertHost />);
    expect(await screen.findByText('Jobs are late')).toBeVisible();
    expect(await screen.findByRole('group', { name: 'For Fi and Wren' })).toBeVisible();
  });
});
