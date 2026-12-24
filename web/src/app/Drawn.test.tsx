import { waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { Drawn } from './Drawn';

function isMarked() {
  return document.documentElement.dataset['drawn'] !== undefined;
}

describe('the drawn mark', () => {
  afterEach(() => {
    delete document.documentElement.dataset['drawn'];
    localStorage.clear();
  });

  it.each([
    { what: 'an enrolled screen', answer: () => session() },
    { what: 'a screen nobody enrolled', answer: () => refuse(401, 'Sign in') },
    { what: 'a session that could not be read', answer: () => refuse(500, 'Server error') },
  ])('is set once the server says who is here: $what', async ({ answer }) => {
    stubApi({ 'GET /session': answer });
    renderUi(<Drawn />);
    await waitFor(() => {
      expect(isMarked()).toBe(true);
    });
    // Kept for the next load: this browser can draw the app.
    expect(localStorage.getItem('wall.drew')).toBe('1');
  });

  it('is not set while the session is unanswered', async () => {
    stubApi({ 'GET /session': () => new Promise(() => undefined) });
    renderUi(<Drawn />);
    await Promise.resolve();
    expect(isMarked()).toBe(false);
    expect(localStorage.getItem('wall.drew')).toBeNull();
  });
});
