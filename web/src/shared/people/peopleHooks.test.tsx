import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { QueryState } from '@/shared/ui/QueryState';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { personDetailList, pillarList } from '@/test/wireFixtures';
import { usePeople } from './usePeople';
import { usePeopleDetails } from './usePeopleDetails';
import { usePillars } from './usePillars';

function Names() {
  const people = usePeople();
  return (
    <QueryState query={people} variant="wall">
      {(list) => <p>{list.map((person) => `${person.name} ${person.leftCount}`).join(', ')}</p>}
    </QueryState>
  );
}

function Details() {
  const people = usePeopleDetails();
  return (
    <QueryState query={people}>
      {(list) => (
        <ul>
          {list.map((person) => (
            <li key={person.id}>
              {person.name}: {person.birthday ?? 'no birthday'}
            </li>
          ))}
        </ul>
      )}
    </QueryState>
  );
}

function Pillars() {
  const pillars = usePillars();
  return (
    <QueryState query={pillars}>
      {(list) => <p>{list.map((pillar) => pillar.name).join(', ')}</p>}
    </QueryState>
  );
}

describe('usePeople', () => {
  it('gives the family in order with what each has left', async () => {
    stubApi();
    renderUi(<Names />);
    expect(await screen.findByText('Colton 3, Haley 7, Philip 7, Winston 6')).toBeInTheDocument();
  });

  it('reports a failure', async () => {
    stubApi({ 'GET /api/v1/people': () => json({ detail: 'Database is down' }, 500) });
    renderUi(<Names />);
    expect(await screen.findByRole('alert')).toHaveTextContent('Database is down');
  });
});

describe('usePeopleDetails', () => {
  it('gives what only a parent may see', async () => {
    stubApi({ 'GET /api/v1/people/details': () => json(personDetailList()) });
    renderUi(<Details />, { theme: 'admin' });
    expect(await screen.findByText('Colton: 1988-03-09')).toBeInTheDocument();
    expect(screen.getByText('Philip: no birthday')).toBeInTheDocument();
  });

  it("shows the server's refusal to anyone else", async () => {
    stubApi({
      'GET /api/v1/people/details': () => json({ title: 'Forbidden', detail: 'Parents only' }, 403),
    });
    renderUi(<Details />, { theme: 'admin' });
    expect(await screen.findByRole('alert')).toHaveTextContent('Parents only');
  });
});

describe('usePillars', () => {
  it('gives the pillars in order', async () => {
    stubApi({ 'GET /api/v1/pillars': () => json(pillarList()) });
    renderUi(<Pillars />, { theme: 'admin' });
    expect(await screen.findByText('Financial, Physical, Relational')).toBeInTheDocument();
  });
});
