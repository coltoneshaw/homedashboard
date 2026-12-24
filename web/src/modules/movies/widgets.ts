import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import { ComingPreview, HomeShelfPreview, NewShelfPreview, WaitingPreview } from './ServerShelf';
import { FridayPreview, FridayTile } from './FridayTile';
import { SearchTile } from './SearchTile';
import {
  ComingTile,
  FilmSheet,
  HomeShelfTile,
  NewShelfTile,
  ShelfSheet,
  WaitingTile,
} from './MoviesTiles';

export const fridayWidget = defineWidget({
  id: 'movies.friday',
  name: 'Family movie night',
  sizes: ['2x2', '2x1', '1x2', '3x2'],
  // Its poster does not fit 2x1 yet: a fitted board takes it only when nothing else fits.
  lastSizes: ['2x1'],
  parse: noSettings,
  Component: FridayTile,
  Preview: FridayPreview,
  // What the server sends before anything is picked.
  emptyState: { 'GET /movies/friday': () => ({ on: '', isPicked: false }) },
});

export const waitingWidget = defineWidget({
  id: 'movies.waiting',
  name: 'Films waiting for a parent',
  sizes: ['2x1', '1x1', '2x2', '1x2'],
  parse: noSettings,
  Component: WaitingTile,
  Preview: WaitingPreview,
  // What the server sends before Seerr has listed anything.
  emptyState: { 'GET /movies/films': () => ({ films: [], kept: false }) },
});

export const comingWidget = defineWidget({
  id: 'movies.coming',
  name: 'Films on their way',
  sizes: ['2x1', '1x1', '1x2'],
  parse: noSettings,
  Component: ComingTile,
  Preview: ComingPreview,
  // What the server sends before Seerr has listed anything.
  emptyState: { 'GET /movies/films': () => ({ films: [], kept: false }) },
});

export const searchWidget = defineWidget({
  id: 'movies.search',
  name: 'Search for a film',
  sizes: ['2x2', '4x2', '3x2'],
  parse: noSettings,
  Component: SearchTile,
});

export const homeShelfWidget = defineWidget({
  id: 'movies.home',
  name: 'Ready to watch at home',
  sizes: ['4x1', '4x2', '3x2', '6x1', '2x2'],
  parse: noSettings,
  Component: HomeShelfTile,
  Preview: HomeShelfPreview,
  // What the server sends before Seerr has listed anything.
  emptyState: { 'GET /movies/films': () => ({ films: [], kept: false }) },
});

export const newShelfWidget = defineWidget({
  id: 'movies.new',
  name: 'New releases',
  sizes: ['4x2', '3x2', '2x2', '6x2'],
  parse: noSettings,
  Component: NewShelfTile,
  Preview: NewShelfPreview,
  // What the server sends before Seerr has listed anything.
  emptyState: { 'GET /movies/films': () => ({ films: [], kept: false }) },
});

export const shelfSheet = defineSheet({ id: 'movies.shelf', Component: ShelfSheet });

export const filmSheet = defineSheet({ id: 'movies.film', Component: FilmSheet });
