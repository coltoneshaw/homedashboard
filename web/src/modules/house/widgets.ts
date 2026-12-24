import type { House } from '@/lib/wire';
import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import {
  AroundPreview,
  AroundTile,
  CamerasPreview,
  CamerasTile,
  LightsPreview,
  LightsSheet,
  PartsSheet,
  LightsTile,
  ScenesPreview,
  ScenesTile,
  SpeakersPreview,
  SpeakersTile,
} from './HouseTiles';

/**
What GET /house answers when the house has nothing for a tile to draw.
*/
const emptyState = {
  'GET /house': (): House => ({
    isConnected: true,
    lights: [],
    scenes: [],
    speakers: [],
    cameras: [],
    signals: { doors: [], lightsLeftOn: 0 },
    isMoreForParents: false,
  }),
};

export const lightsWidget = defineWidget({
  id: 'house.lights',
  name: 'Lights',
  sizes: ['2x2', '2x1', '1x2', '3x2'],
  parse: noSettings,
  Component: LightsTile,
  Preview: LightsPreview,
  emptyState,
});

export const scenesWidget = defineWidget({
  id: 'house.scenes',
  name: 'Scenes',
  sizes: ['2x1', '1x1', '1x2', '2x2'],
  // One scene and '+3 more' is worse than a second page: 1x1 only when nothing else fits.
  lastSizes: ['1x1'],
  parse: noSettings,
  Component: ScenesTile,
  Preview: ScenesPreview,
  emptyState,
});

export const speakersWidget = defineWidget({
  id: 'house.speakers',
  name: 'Speakers',
  sizes: ['2x2', '2x1', '1x2'],
  parse: noSettings,
  Component: SpeakersTile,
  Preview: SpeakersPreview,
  emptyState,
});

export const camerasWidget = defineWidget({
  id: 'house.cameras',
  name: 'Cameras',
  sizes: ['1x1', '2x1', '2x2'],
  notices: ['house.doorbell'],
  parse: noSettings,
  Component: CamerasTile,
  Preview: CamerasPreview,
  emptyState,
});

export const aroundWidget = defineWidget({
  id: 'house.around',
  name: 'Around the house',
  sizes: ['2x3', '2x2', '1x3', '1x2', '2x1'],
  notices: ['house.garage'],
  parse: noSettings,
  Component: AroundTile,
  Preview: AroundPreview,
  emptyState,
});

export const lightsSheet = defineSheet({ id: 'house.lights', Component: LightsSheet });

export const partsSheet = defineSheet({ id: 'house.parts', Component: PartsSheet });
