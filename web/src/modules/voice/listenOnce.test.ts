import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { listenOnce } from './listenOnce';

const stopTrack = vi.fn();
const heard = { loud: 0 };

class FakeRecorder extends EventTarget {
  state = 'inactive';
  mimeType = 'audio/webm';
  start() {
    this.state = 'recording';
  }
  stop() {
    this.state = 'inactive';
    this.dispatchEvent(Object.assign(new Event('dataavailable'), { data: new Blob(['x']) }));
    this.dispatchEvent(new Event('stop'));
  }
}

class FakeContext {
  createAnalyser() {
    return {
      fftSize: 0,
      getByteTimeDomainData: (data: Uint8Array) => {
        data.fill(128 + heard.loud);
      },
    };
  }
  createMediaStreamSource() {
    return { connect: () => undefined };
  }
  close() {
    return Promise.resolve();
  }
}

describe('listenOnce', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    heard.loud = 0;
    stopTrack.mockClear();
    vi.stubGlobal('MediaRecorder', FakeRecorder);
    vi.stubGlobal('AudioContext', FakeContext);
    vi.stubGlobal('navigator', {
      mediaDevices: {
        getUserMedia: () => Promise.resolve({ getTracks: () => [{ stop: stopTrack }] }),
      },
    });
  });
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  it('ends when the speaker stops and lets go of the microphone', async () => {
    const listening = await listenOnce();
    heard.loud = 60;
    await vi.advanceTimersByTimeAsync(500);
    heard.loud = 0;
    await vi.advanceTimersByTimeAsync(1300);
    await expect(listening.recording).resolves.toBeInstanceOf(Blob);
    expect(stopTrack).toHaveBeenCalled();
  });

  it('ends at 15 seconds when nobody stops', async () => {
    const listening = await listenOnce();
    await vi.advanceTimersByTimeAsync(15_100);
    await expect(listening.recording).resolves.toBeInstanceOf(Blob);
  });

  it('drops what was heard on cancel and keeps nothing in storage', async () => {
    const open = vi.fn();
    vi.stubGlobal('indexedDB', { open });
    const listening = await listenOnce();
    listening.cancel();
    await expect(listening.recording).resolves.toBeUndefined();
    expect(stopTrack).toHaveBeenCalled();
    expect(open).not.toHaveBeenCalled();
  });
});
