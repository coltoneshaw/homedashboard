import { act, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import {
  board,
  idlePhotos,
  moduleEntry,
  moduleList,
  personList,
  session,
  themes,
} from '@/test/wireFixtures';
import { App } from './App';
import { modules } from './modules';

const IDLE = 30;
const SECOND = 1000;

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
});
afterEach(() => {
  vi.useRealTimers();
});

describe('a wall left on a page the server keeps from it', () => {
  it('goes idle like any other page: Page not found draws a seat and the screen has a place', async () => {
    const [module] = modules;
    if (!module) throw new Error('no modules');
    stubApi({
      'GET /session': () => session({ deviceKind: 'wall', idleSeconds: IDLE }),
      'GET /people': () => personList(),
      'GET /themes': () => themes({ themes: [] }),
      'GET /notices': () => ({ notices: [] }),
      'GET /boards/{key}': () => board(),
      'GET /idle/photos': () => idlePhotos({ state: 'notFound', photos: [] }),
      // The module is on, and offers no page at all: every address of it is closed.
      'GET /modules': () =>
        moduleList({
          modules: [
            moduleEntry({
              id: module.id,
              name: module.name,
              about: '',
              isEnabled: true,
              isCore: false,
              pages: [],
            }),
          ],
        }),
    });
    const path = module.routes?.[0]?.path.replace(/[:*?].*$/, '') ?? '/';
    renderUi(<App />, { route: path });
    expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeVisible();
    await act(async () => {
      await vi.advanceTimersByTimeAsync((IDLE + 1) * SECOND);
    });
    expect(await screen.findByRole('region', { name: 'Idle wall' })).toBeInTheDocument();
  });
});
