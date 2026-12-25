import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderModule } from '@/test/renderModule';
import { requestsSeen } from '@/test/stubApi';
import { goalsModule } from '@/modules/goals/module';

describe('what one page load asks the server', () => {
  it('asks for each thing once on Goals', async () => {
    renderModule(goalsModule, { at: '/goals', who: 'wall', api: goalsStubs() });
    expect(await screen.findByRole('heading', { name: 'Goals' })).toBeVisible();
    await vi.waitFor(() => {
      expect(new Set(requestsSeen()).size).toBeGreaterThan(4);
    });
    const all = requestsSeen();
    const twice = [...new Set(all)].filter(
      (one) => all.filter((again) => again === one).length > 1,
    );
    expect(twice).toEqual([]);
  });
});
