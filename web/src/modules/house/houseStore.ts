import { createSampleStore } from '@/lib/sampleStore';
import { sampleLightsOn, sampleSignals, sampleSpeakers } from './houseFixtures';
import type { HouseSignals, Scene, SceneId, Speaker } from './houseFixtures';

interface House {
  lightsOn: readonly string[];
  /**
  The scene that set the house, until something is changed by hand.
  */
  scene: SceneId | undefined;
  speakers: readonly Speaker[];
  signals: HouseSignals;
  isDryerRunning: boolean;
}

const store = createSampleStore<House>({
  lightsOn: sampleLightsOn,
  scene: undefined,
  speakers: sampleSpeakers,
  signals: sampleSignals,
  isDryerRunning: false,
});

/**
The house as every House tile sees it, and the ways to change it. A scene
reaches across lights, speakers and locks, so they are kept together.
Nothing here reaches a real light or lock until Home Assistant is
connected; every change lasts while the app is open.
*/
export function useHouse() {
  const house = store.useValue();
  return {
    ...house,
    setLights: (ids: readonly string[], isOn: boolean) => {
      store.change((previous) => {
        const others = previous.lightsOn.filter((id) => !ids.includes(id));
        return { ...previous, scene: undefined, lightsOn: isOn ? [...others, ...ids] : others };
      });
    },
    run: (chosen: Scene) => {
      store.change((previous) => ({
        ...previous,
        scene: chosen.id,
        lightsOn: chosen.lightsOn,
        speakers: chosen.isQuiet
          ? previous.speakers.map((speaker) => ({ ...speaker, isPlaying: false }))
          : previous.speakers,
        signals: chosen.isLockingUp
          ? { ...previous.signals, isFrontLocked: true, isBackLocked: true, isGarageOpen: false }
          : previous.signals,
      }));
    },
    changeSpeaker: (id: string, change: Partial<Speaker>) => {
      store.change((previous) => ({
        ...previous,
        speakers: previous.speakers.map((speaker) =>
          speaker.id === id ? { ...speaker, ...change } : speaker,
        ),
      }));
    },
    change: (next: Partial<HouseSignals>) => {
      store.change((previous) => ({ ...previous, signals: { ...previous.signals, ...next } }));
    },
    moveWash: () => {
      store.change((previous) => ({
        ...previous,
        isDryerRunning: true,
        signals: { ...previous.signals, isWasherWaiting: false },
      }));
    },
  };
}
