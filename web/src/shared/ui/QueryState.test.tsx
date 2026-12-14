import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { usePillars } from '@/shared/people/usePillars';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { pillarList } from '@/test/wireFixtures';
import { QueryState } from './QueryState';

interface PillarsProperties {
  variant?: 'admin' | 'wall';
  errorTitle?: string;
}

function Pillars({ variant, errorTitle }: PillarsProperties) {
  const pillars = usePillars();
  return (
    <QueryState
      query={pillars}
      {...(variant === undefined ? {} : { variant })}
      {...(errorTitle === undefined ? {} : { errorTitle })}
    >
      {(list) => <p>{list.length} pillars</p>}
    </QueryState>
  );
}

/**
An answer that arrives when the test says so, so the loading state can be seen.
*/
function held() {
  const state: { release: (response: Response) => void } = { release: () => undefined };
  const response = new Promise<Response>((resolve) => {
    state.release = resolve;
  });
  return {
    response,
    release: (answer: Response) => {
      state.release(answer);
    },
  };
}

describe('QueryState', () => {
  it('shows a loader, then the data', async () => {
    const pending = held();
    stubApi({ 'GET /api/v1/pillars': () => pending.response });
    renderUi(<Pillars />, { theme: 'admin' });
    expect(screen.getByLabelText('Loading')).toBeInTheDocument();

    pending.release(json(pillarList()));
    expect(await screen.findByText('3 pillars')).toBeInTheDocument();
    expect(screen.queryByLabelText('Loading')).not.toBeInTheDocument();
  });

  it("shows the server's sentence under a title when the request fails", async () => {
    stubApi({ 'GET /api/v1/pillars': () => json({ detail: 'Database is down' }, 500) });
    renderUi(<Pillars errorTitle="Could not load the pillars" />, { theme: 'admin' });
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Could not load the pillars');
    expect(alert).toHaveTextContent('Database is down');
  });

  it('says it is loading in words on the wall, then shows the data', async () => {
    const pending = held();
    stubApi({ 'GET /api/v1/pillars': () => pending.response });
    renderUi(<Pillars variant="wall" />);
    expect(screen.getByRole('status')).toHaveTextContent('Loading');

    pending.release(json(pillarList()));
    expect(await screen.findByText('3 pillars')).toBeInTheDocument();
  });

  it('shows a failure on the wall too', async () => {
    stubApi({ 'GET /api/v1/pillars': () => json({ detail: 'Database is down' }, 500) });
    renderUi(<Pillars variant="wall" />);
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Could not load');
    expect(alert).toHaveTextContent('Database is down');
  });
});
