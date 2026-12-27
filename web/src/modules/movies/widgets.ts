import { defineSheet, defineWidget, noSettings } from '@/shared/board';
import { ComingPreview, HomeShelfPreview, NewShelfPreview, WaitingPreview } from './ServerShelf';
import { FridayPreview, FridayTile, PlainFridayTile } from './FridayTile';
import { SearchTile } from './SearchTile';
import { FILM_SHEET, SHELF_SHEET } from './sheets';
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
  // Its poster does not fit 2x1 yet: a fitted board never steps it down to it.
  lastSizes: ['2x1'],
  parse: noSettings,
  looks: [
    { id: 'poster', name: 'Poster', Component: FridayTile },
    { id: 'plain', name: 'Plain', Component: PlainFridayTile },
  ],
  Preview: FridayPreview,
  // What the server sends before anything is picked.
  emptyState: { 'GET /movies/friday': () => ({ on: '', isPicked: false }) },
});

export const waitingWidget = defineWidget({
  id: 'movies.waiting',
  name: 'Films waiting for a parent',
  sizes: ['2x1', '1x1', '2x2'],
  parse: noSettings,
  Component: WaitingTile,
  Preview: WaitingPreview,
  // What the server sends before Seerr has listed anything.
  emptyState: { 'GET /movies/films': () => ({ films: [], kept: false }) },
});

export const comingWidget = defineWidget({
  id: 'movies.coming',
  name: 'Films on their way',
  sizes: ['2x1', '1x1'],
  parse: noSettings,
  Component: ComingTile,
  notices: ['movies.failed'],
  Preview: ComingPreview,
  // What the server sends before Seerr has listed anything.
  emptyState: { 'GET /movies/films': () => ({ films: [], kept: false }) },
});

export const searchWidget = defineWidget({
  id: 'movies.search',
  name: 'Search for a film',
  sizes: ['2x1', '4x2'],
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

/**
A shelf's full list, or a search.
*/
export const shelfSheet = defineSheet({ id: SHELF_SHEET, Component: ShelfSheet });

/**
One film, to read about and ask for.
*/
export const filmSheet = defineSheet({ id: FILM_SHEET, Component: FilmSheet });
