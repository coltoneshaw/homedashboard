import { apiBlob } from '@/lib/api';
import { playBytes, unlockAudio } from '@/shared/sounds';
import type { Playing } from '@/shared/sounds';
import { outcomeOfRefusal } from './speech';
import type { Speaker } from './speech';

/**
The speaker for a wall: asks the server for the sentence as sound and plays it through the shared
audio context (`playBytes`), one sound at a time. A press while another is on stops that one; a
stop in the middle of the asking plays nothing. However it ends it says so once, and a refusal
(quiet hours, off, down, busy) is told as the outcome and never shown.
*/
export function webSpeaker(): Speaker {
  let playing: Playing | undefined;
  // Each press and each stop is a new turn: what comes back for an older turn is dropped.
  let turn = 0;
  return {
    speak: (sentence, onEnd) => {
      turn += 1;
      const mine = turn;
      // The press is the tap the browser wants before it lets sound start: unlock here, inside it,
      // not after the sound has come back.
      unlockAudio();
      void (async () => {
        try {
          const sound = await apiBlob('POST /speech/say', { body: { text: sentence } });
          if (mine !== turn) return;
          const started = await playBytes(sound);
          if (mine !== turn) {
            started?.stop();
            return;
          }
          if (!started) {
            onEnd('refused');
            return;
          }
          playing = started;
          await started.ended;
          if (mine !== turn) return;
          playing = undefined;
          onEnd('done');
        } catch (error: unknown) {
          if (mine !== turn) return;
          const { outcome, waitSeconds } = outcomeOfRefusal(error);
          if (waitSeconds === undefined) onEnd(outcome);
          else onEnd(outcome, waitSeconds);
        }
      })();
    },
    stop: () => {
      turn += 1;
      playing?.stop();
      playing = undefined;
    },
  };
}
