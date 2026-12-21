import { test as base, expect } from '@playwright/test';

/**
The seed's PINs: both are parents' (the seed's kids have none).
*/
const pins = { parent: '1234', otherParent: '4321' } as const;

/**
`test` for a flow on the wall. Its `page` is a browser the family has
enrolled, as the wall is: start a spec with

    import { test } from './wall';

and the page opens straight onto the dashboard. Asking for `asParent` as
well gives the same browser after a parent has entered their PIN, for a flow
that changes something.
*/
export const test = base.extend<{ asParent: undefined }>({
  page: async ({ page }, provide) => {
    const token = process.env['E2E_DEVICE_TOKEN'];
    if (!token) {
      throw new Error('no device token: run through `make ui-e2e`, or set E2E_DEVICE_TOKEN');
    }
    const enrolled = await page.request.post('/api/v1/session/device', { data: { token } });
    expect(enrolled.ok(), 'the seed device enrols').toBe(true);
    await provide(page);
  },
  asParent: async ({ page }, provide) => {
    const signedIn = await page.request.post('/api/v1/session/pin', {
      data: { pin: pins.parent },
    });
    expect(signedIn.ok(), "the seed parent's PIN signs in").toBe(true);
    await provide(undefined);
  },
});
