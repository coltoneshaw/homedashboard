import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderUi, stubApi } from '@/test/renderUi';
import { moduleEntry, moduleList, person, session } from '@/test/wireFixtures';
import { App } from './App';

const alex = person({ id: 1, name: 'Alex', color: '#9ec9ff', role: 'parent' });

const manifest = () =>
  moduleList({
    widgets: [],
    modules: [
      moduleEntry({
        id: 'today',
        name: 'Today',
        about: '',
        isEnabled: true,
        isCore: true,
        pages: ['/today'],
      }),
    ],
  });

const pending = {
  kind: 'pin' as const,
  role: 'parent' as const,
  personId: 1,
  canAdmin: true,
  onboardingStep: 'family' as const,
  onboardingPending: true,
  householdName: 'The Alder House',
};

beforeEach(() => {
  sessionStorage.clear();
});

describe('the first-time setup steps in the shell', () => {
  it.each([
    {
      case: 'a parent whose household is not set up',
      reader: pending,
      sees: true,
    },
    {
      case: 'a parent with setup finished',
      reader: { ...pending, onboardingStep: 'done' as const, onboardingPending: false },
      sees: false,
    },
    {
      case: 'a kid, whose session has no onboarding keys',
      reader: { kind: 'pin' as const, role: 'kid' as const, personId: 3 },
      sees: false,
    },
    {
      case: 'a bare screen, whose session has no onboarding keys',
      reader: { kind: 'device' as const },
      sees: false,
    },
  ])('shows Finish setting up to $case: $sees', async ({ reader, sees }) => {
    stubApi({
      'GET /session': () => session(reader),
      'GET /modules': manifest,
      'GET /people': () => ({ people: [alex] }),
    });
    renderUi(<App />);
    if (sees) {
      expect(await screen.findByRole('heading', { name: 'Finish setting up' })).toBeVisible();
    } else {
      await screen.findByRole('main');
      expect(screen.queryByRole('heading', { name: 'Finish setting up' })).not.toBeInTheDocument();
    }
  });

  it('Later leaves setup pending and shows the wall', async () => {
    stubApi({
      'GET /session': () => session(pending),
      'GET /modules': manifest,
      'GET /people': () => ({ people: [alex] }),
    });
    renderUi(<App />);
    await userEvent.click(await screen.findByRole('button', { name: 'Later' }));
    expect(screen.queryByRole('heading', { name: 'Finish setting up' })).not.toBeInTheDocument();
  });
});
