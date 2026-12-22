import { describe, expect, it } from 'vitest';
import { stubApi } from './stubApi';

const order = () => Response.json({ answered: 'order' });
const one = () => Response.json({ answered: 'one job' });

async function put(path: string) {
  const response = await fetch(`/api/v1${path}`, { method: 'PUT', body: '{}' });
  return ((await response.json()) as { answered: string }).answered;
}

describe('stubApi route matching', () => {
  it.each([
    {
      name: 'the fixed route listed first',
      stubs: { 'PUT /chores/jobs/order': order, 'PUT /chores/jobs/{id}': one },
    },
    {
      name: 'the fixed route listed last',
      stubs: { 'PUT /chores/jobs/{id}': one, 'PUT /chores/jobs/order': order },
    },
  ])('answers the fixed path, with $name', async ({ stubs }) => {
    stubApi(stubs);
    expect(await put('/chores/jobs/order')).toBe('order');
    expect(await put('/chores/jobs/7')).toBe('one job');
  });
});
