import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderAdmin } from '@/test/renderUi';
import { voiceModule } from './module';

afterEach(() => vi.unstubAllGlobals());

describe('Talk admin', () => {
  it.each([
    { secure: false, shown: true },
    { secure: true, shown: false },
  ])('on a secure screen $secure the https line shows $shown', async ({ secure, shown }) => {
    vi.stubGlobal('isSecureContext', secure);
    renderAdmin(voiceModule, 'talk', { api: {} });
    await screen.findByRole('heading', { name: 'Talk' });
    expect(screen.queryByText('Talk needs https on this screen.') !== null).toBe(shown);
  });
});
