import { describe, expect, it } from 'vitest';
import { FakeEventSource } from '@/test/fakeEventSource';
import { renderUi } from '@/test/renderUi';
import { LiveUpdates } from './LiveUpdates';

describe('LiveUpdates', () => {
  it('holds one stream open while the screen is signed in, and closes it on leaving', () => {
    const { unmount } = renderUi(<LiveUpdates />);
    expect(FakeEventSource.instances).toHaveLength(1);
    const stream = FakeEventSource.latest();
    expect(stream.url).toBe('/api/v1/events');
    expect(stream.closed).toBe(false);

    unmount();
    expect(stream.closed).toBe(true);
  });

  it('opens nothing for a browser that is not enrolled', () => {
    renderUi(<LiveUpdates />, { session: { authenticated: false, kind: 'none' }, theme: 'admin' });
    expect(FakeEventSource.instances).toHaveLength(0);
  });
});
