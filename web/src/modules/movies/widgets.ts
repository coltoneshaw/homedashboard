import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import {
  ComingTile,
  FilmSheet,
  FridayTile,
  HomeShelfTile,
  NewShelfTile,
  SampleFilmsTile,
  SearchTile,
  WaitingTile,
} from './MoviesTiles';

export const fridayWidget = defineWidget({
  id: 'movies.friday',
  name: 'Family movie night',
  sizes: ['2x2', '2x1', '1x2', '3x2'],
  parse: noSettings,
  Component: FridayTile,
});

export const waitingWidget = defineWidget({
  id: 'movies.waiting',
  name: 'Films waiting for a parent',
  sizes: ['2x1', '1x1', '2x2', '1x2'],
  parse: noSettings,
  Component: WaitingTile,
});

export const comingWidget = defineWidget({
  id: 'movies.coming',
  name: 'Films on their way',
  sizes: ['2x1', '1x1', '1x2'],
  parse: noSettings,
  Component: ComingTile,
});

export const searchWidget = defineWidget({
  id: 'movies.search',
  name: 'Search for a film',
  sizes: ['4x1', '2x1', '3x1', '6x1'],
  parse: noSettings,
  Component: SearchTile,
});

export const homeShelfWidget = defineWidget({
  id: 'movies.home',
  name: 'Ready to watch at home',
  sizes: ['4x1', '4x2', '3x2', '6x1', '2x2'],
  parse: noSettings,
  Component: HomeShelfTile,
});

export const newShelfWidget = defineWidget({
  id: 'movies.new',
  name: 'New releases',
  sizes: ['4x1', '4x2', '3x2', '6x1', '2x2'],
  parse: noSettings,
  Component: NewShelfTile,
});

export const sampleFilmsWidget = defineWidget({
  id: 'movies.notice',
  name: 'Sample films notice',
  sizes: ['2x1', '1x1', '3x1'],
  parse: noSettings,
  Component: SampleFilmsTile,
});

export const filmSheet = defineSheet({ id: 'movies.film', Component: FilmSheet });
