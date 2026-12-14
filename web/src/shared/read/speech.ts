/**
Something that can say a sentence out loud. The wall uses the browser's own
voice; tests pass one that records what it was asked to say.
*/
export interface Speaker {
  /**
  False when this screen has no voice at all.
  */
  available: () => boolean;
  /**
  Says the text, cutting off whatever was being said.
  */
  speak: (text: string) => void;
  cancel: () => void;
}

function hasVoice(): boolean {
  return 'speechSynthesis' in globalThis && 'SpeechSynthesisUtterance' in globalThis;
}

/**
The browser's speech synthesis.
*/
export const browserSpeaker: Speaker = {
  available: hasVoice,
  speak(text) {
    if (!hasVoice()) return;
    speechSynthesis.cancel();
    speechSynthesis.speak(new SpeechSynthesisUtterance(text));
  },
  cancel() {
    if (hasVoice()) speechSynthesis.cancel();
  },
};

const MAX_SPOKEN = 200;

/**
What to say for a tap on this element: the `data-say` sentence of the nearest
ancestor that has one, else the element's own text, at most 200 characters.
*/
export function spokenText(target: Element): string {
  const said = target.closest<HTMLElement>('[data-say]')?.dataset['say'];
  const text = said ?? target.textContent;
  return text.replaceAll(/\s+/g, ' ').trim().slice(0, MAX_SPOKEN);
}
