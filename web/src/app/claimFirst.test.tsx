import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { samplePeople } from '@/shared/ds/fixtures/peopleFixtures';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { health } from '@/test/wireFixtures';
import { App } from './App';

/**
A browser nobody has enrolled, whose GET /session is held until `answer`.
Every other read is refused as the server refuses it: not enrolled.
*/
function unclaimed() {
  let answer: (response: Response) => void = () => undefined;
  const notEnrolled = () => refuse(401, 'This browser is not enrolled.');
  stubApi({
    'GET /session': () =>
      new Promise<Response>((resolve) => {
        answer = resolve;
      }),
    'GET /health': () => health({ version: 'v0.0.0' }),
    'GET /modules': notEnrolled,
    'GET /people': notEnrolled,
    'GET /themes': notEnrolled,
    'GET /notices': notEnrolled,
    'GET /boards/{key}': notEnrolled,
    'POST /session/claim': () => ({
      code: 'K7QM-3XPD',
      expiresAt: '2099-01-01T00:00:00Z',
      pollSeconds: 3,
    }),
    'GET /session/claim': () => ({ state: 'waiting', expiresAt: '2099-01-01T00:00:00Z' }),
  });
  return { notEnrolled: () => answer(notEnrolled()) };
}

const names = new RegExp(`\\b(${samplePeople.map((person) => person.name).join('|')})\\b`);

describe('a browser before it knows who it is', () => {
  it.each(['/today', '/me/1', '/chores'])(
    'at %s names nobody, then draws only the claim code',
    async (route) => {
      const server = unclaimed();
      renderUi(<App />, { route });
      // While the session is on its way nobody is named and no claim code is guessed.
      expect(screen.queryByRole('heading', { name: 'K7QM' })).not.toBeInTheDocument();
      expect(document.body.textContent).not.toMatch(names);
      server.notEnrolled();
      expect(await screen.findByRole('heading', { name: 'K7QM' })).toBeVisible();
      expect(screen.queryByRole('navigation', { name: 'Screens' })).not.toBeInTheDocument();
      expect(document.body.textContent).not.toMatch(names);
    },
  );
});
