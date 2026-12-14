import { describe, expect, it, vi } from 'vitest';
import { browserSpeaker, spokenText } from './speech';

function element(html: string): Element {
  const holder = document.createElement('div');
  holder.innerHTML = html;
  const found = holder.querySelector('[data-target]');
  if (found === null) throw new Error('mark the target with data-target');
  return found;
}

/**
Replaces the browser's voice with one that records what it was asked to do.
*/
function stubVoice() {
  const voice = { speak: vi.fn(), cancel: vi.fn() };
  vi.stubGlobal('speechSynthesis', voice);
  return voice;
}

describe('spokenText', () => {
  it('uses the sentence of the nearest element that has one', () => {
    const target = element(
      '<div data-say="Everything today."><button data-say="Feed the dogs. For Philip."><span data-target>Feed the dogs</span></button></div>',
    );
    expect(spokenText(target)).toBe('Feed the dogs. For Philip.');
  });

  it("falls back to the element's own text, tidied", () => {
    const target = element('<p data-target>  Dinner\n   tonight:   <b>tacos</b> </p>');
    expect(spokenText(target)).toBe('Dinner tonight: tacos');
  });

  it('stops at 200 characters', () => {
    const target = element(`<p data-target>${'word '.repeat(100)}</p>`);
    expect(spokenText(target)).toHaveLength(200);
  });
});

describe('browserSpeaker', () => {
  it("says the text with the browser's voice, cutting off what was being said", () => {
    const voice = stubVoice();
    expect(browserSpeaker.available()).toBe(true);
    browserSpeaker.speak('Feed the dogs.');
    expect(voice.cancel).toHaveBeenCalledTimes(1);
    expect(voice.speak).toHaveBeenCalledWith(expect.objectContaining({ text: 'Feed the dogs.' }));
  });

  it('stops talking when asked', () => {
    const voice = stubVoice();
    browserSpeaker.cancel();
    expect(voice.cancel).toHaveBeenCalledTimes(1);
    expect(voice.speak).not.toHaveBeenCalled();
  });

  it('is unavailable, and silent, on a screen with no voice', () => {
    // Stubbed first so vitest puts the global back afterwards, then removed:
    // a browser without speech has no such property at all.
    vi.stubGlobal('speechSynthesis', undefined);
    delete (globalThis as Record<string, unknown>)['speechSynthesis'];
    expect(browserSpeaker.available()).toBe(false);
    expect(() => {
      browserSpeaker.speak('Feed the dogs.');
      browserSpeaker.cancel();
    }).not.toThrow();
  });
});
