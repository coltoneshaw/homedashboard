import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import {
  AroundTile,
  CamerasTile,
  LightsSheet,
  LightsTile,
  SampleNoticeTile,
  ScenesTile,
  SpeakersTile,
} from './HouseTiles';

export const lightsWidget = defineWidget({
  id: 'house.lights',
  name: 'Lights',
  sizes: ['2x2', '2x1', '1x2', '3x2'],
  parse: noSettings,
  Component: LightsTile,
});

export const scenesWidget = defineWidget({
  id: 'house.scenes',
  name: 'Scenes',
  sizes: ['2x1', '1x1', '1x2', '2x2'],
  parse: noSettings,
  Component: ScenesTile,
});

export const speakersWidget = defineWidget({
  id: 'house.speakers',
  name: 'Speakers',
  sizes: ['2x2', '2x1', '1x2'],
  parse: noSettings,
  Component: SpeakersTile,
});

export const camerasWidget = defineWidget({
  id: 'house.cameras',
  name: 'Cameras',
  sizes: ['1x1', '2x1', '2x2'],
  notices: ['house.doorbell'],
  parse: noSettings,
  Component: CamerasTile,
});

export const aroundWidget = defineWidget({
  id: 'house.around',
  name: 'Around the house',
  sizes: ['2x3', '2x2', '1x3', '1x2'],
  notices: ['house.garage'],
  parse: noSettings,
  Component: AroundTile,
});

export const sampleNoticeWidget = defineWidget({
  id: 'house.notice',
  name: 'Sample content notice',
  sizes: ['1x1', '2x1', '3x1'],
  parse: noSettings,
  Component: SampleNoticeTile,
});

export const lightsSheet = defineSheet({ id: 'house.lights', Component: LightsSheet });
