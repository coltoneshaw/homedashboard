import { type ReactNode, useEffect, useState } from 'react';
import { ReadAloudContext } from './readAloudContext';
import { type Speaker, browserSpeaker, spokenText } from './speech';

interface ReadAloudProviderProperties {
  speaker?: Speaker | undefined;
  children: ReactNode;
}

/**
Read to me, for every wall screen at once.

While it is on, one capture-phase click listener around the wall takes every
tap: it says the nearest `data-say` sentence, or else the text of what was
tapped, and stops the event so nothing acts. Only the element marked
`data-read-toggle` (the Read to me button) still works. It stays on across
navigation; the idle rules turn it off.
*/
export function ReadAloudProvider({
  speaker = browserSpeaker,
  children,
}: ReadAloudProviderProperties) {
  const [wanted, setWanted] = useState(false);
  const [scope, setScope] = useState<HTMLDivElement | null>(null);
  const isAvailable = speaker.available();
  const isOn = wanted && isAvailable;

  useEffect(() => {
    if (!isOn || scope === null) return;
    const read = (event: MouseEvent) => {
      const target = event.target;
      if (!(target instanceof Element) || target.closest('[data-read-toggle]') !== null) return;
      event.preventDefault();
      event.stopPropagation();
      const text = spokenText(target);
      if (text !== '') speaker.speak(text);
    };
    scope.addEventListener('click', read, { capture: true });
    return () => {
      scope.removeEventListener('click', read, true);
    };
  }, [isOn, scope, speaker]);

  const turnOff = () => {
    speaker.cancel();
    setWanted(false);
  };
  const toggle = () => {
    if (isOn) {
      turnOff();
      return;
    }
    // A screen with no voice has nothing to turn on.
    if (!isAvailable) return;
    setWanted(true);
    speaker.speak('Read to me is on. Tap anything to hear it.');
  };

  return (
    <ReadAloudContext value={{ on: isOn, available: isAvailable, toggle, turnOff }}>
      <div ref={setScope} style={{ display: 'contents' }}>
        {children}
      </div>
    </ReadAloudContext>
  );
}
