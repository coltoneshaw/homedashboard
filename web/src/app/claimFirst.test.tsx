import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { samplePeople } from '@/shared/ds';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { health } from '@/test/wireFixtures';
import { App } from './App';

const notEnrolled = () => refuse(401, 'This browser is not enrolled.');

/**
A browser nobody has enrolled, whose GET /session is held until it is told
`notEnrolled`. Every other read is refused as the server refuses it.
*/
function unclaimed() {
  let answer: ((response: Response) => void) | undefined;
  // eslint-disable-next-line unicorn/prefer-promise-with-resolvers -- the TypeScript lib here (ES2023) has no Promise.withResolvers
  const held = new Promise<Response>((resolve) => {
    answer = resolve;
  });
  stubApi({
    'GET /session': () => held,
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
  return {
    notEnrolled: () => {
      answer?.(notEnrolled());
    },
  };
}

const names = new RegExp(String.raw`\b(${samplePeople.map((person) => person.name).join('|')})\b`);

describe('a browser before it knows who it is', () => {
  it.each(['/today', '/me/1', '/chores'])(
    'at %s draws the background only, then only the claim code',
    async (route) => {
      const server = unclaimed();
      renderUi(<App />, { route });
      // While the session is on its way: the background only. No tab, no
      // title, nobody named and no claim code guessed.
      expect(screen.queryByRole('navigation')).not.toBeInTheDocument();
      expect(screen.queryByRole('link')).not.toBeInTheDocument();
      expect(screen.queryByRole('heading')).not.toBeInTheDocument();
      expect(document.body.textContent).not.toMatch(names);
      server.notEnrolled();
      expect(await screen.findByRole('heading', { name: 'K7QM' })).toBeVisible();
      expect(screen.queryByRole('navigation', { name: 'Screens' })).not.toBeInTheDocument();
      expect(document.body.textContent).not.toMatch(names);
    },
  );
});
