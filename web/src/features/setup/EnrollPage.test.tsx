import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { setStubSession } from '@/test/stubSession';
import { enrollDevice } from '@/test/wireFixtures';
import { EnrollPage } from './EnrollPage';

const TOKEN = enrollDevice().token;

/**
Opens the page as a browser that is not enrolled, at an enrol link carrying
`fragment`.
*/
function openLink(fragment: string) {
  history.replaceState(null, '', `/enroll${fragment}`);
  return renderUi(<EnrollPage />, {
    theme: 'admin',
    route: '/enroll',
    path: '/enroll',
    session: { authenticated: false, kind: 'none' },
  });
}

afterEach(() => {
  history.replaceState(null, '', '/');
});

describe('EnrollPage', () => {
  it("hands the link's token to the server, then opens the wall as an enrolled screen", async () => {
    const sent: unknown[] = [];
    stubApi({
      'POST /api/v1/session/device': ({ body }) => {
        sent.push(body);
        // The cookie is set: from here on the server knows this screen.
        setStubSession();
        return new Response(null, { status: 204 });
      },
    });
    openLink(`#${TOKEN}`);

    expect(await screen.findByText('Went to /')).toBeInTheDocument();
    expect(sent).toEqual([{ token: TOKEN }]);
  });

  it('takes the token out of the address bar', async () => {
    stubApi({ 'POST /api/v1/session/device': () => new Response(null, { status: 204 }) });
    openLink(`#${TOKEN}`);
    await screen.findByText('Went to /');
    expect(location.hash).toBe('');
    expect(location.pathname).toBe('/enroll');
  });

  it('says why when the server refuses the link, and tries again when asked', async () => {
    let tries = 0;
    stubApi({
      'POST /api/v1/session/device': () => {
        tries += 1;
        return tries === 1
          ? json(
              {
                title: 'Unauthorized',
                status: 401,
                detail: 'That link does not work any more. Ask a parent for a new one.',
              },
              401,
            )
          : new Response(null, { status: 204 });
      },
    });
    openLink(`#${TOKEN}`);

    expect(
      await screen.findByRole('heading', { name: 'This screen could not be set up' }),
    ).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent(
      'That link does not work any more. Ask a parent for a new one.',
    );

    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('Went to /')).toBeInTheDocument();
    expect(tries).toBe(2);
  });

  it.each([
    ['no code at all', ''],
    ['a code that was cut off', '#hdd_short'],
  ])('asks nothing of the server for a link with %s', async (_what, fragment) => {
    // Nothing is stubbed for POST: a request would fail the test by name.
    stubApi();
    openLink(fragment);
    expect(
      await screen.findByRole('heading', { name: 'This link is not complete' }),
    ).toBeInTheDocument();
    expect(screen.getByText(/scan the code a parent gets in Admin/)).toBeInTheDocument();
  });
});
