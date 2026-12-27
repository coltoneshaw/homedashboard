import type { OutputAsk, OutputStatus } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import type { Module } from './module';

/**
A tile already filled in: another widget with its settings set, offered in
the gallery under the module that brings it. "Miles this week" is a number
tile that follows the miles run over the week.
*/
export interface ReadyTile {
  /**
  "module.name": "fitness.miles-week".
  */
  id: string;
  name: string;
  /**
  The widget it is, by id: one a parent can add any number of times.
  */
  widget: string;
  size: TileSize;
  /**
  The widget's settings, less the number it follows.
  */
  settings: Readonly<Record<string, unknown>>;
  /**
  The number it follows: the follow field it goes in and what is read. It is
  offered only to a reader the server offers that output.
  */
  follows: { field: string; ask: OutputAsk };
  /**
  True when the number is one person's: adding it asks which of you, unless
  the board is already one person's.
  */
  isPersonal?: boolean;
  /**
  One choice of the number's own a parent makes on adding it, as "Which of
  you?" asks a person: the account, the category. The choices are the field's
  as the server sends them to this reader, less those without one of `tags`
  when it names some; the tile is offered only when there is one at least.
  */
  asks?: ReadyAsk;
  /**
  The settings its picture in the gallery is drawn with.
  */
  preview?: unknown;
  /**
  Made-up numbers its picture draws as an answer of its number, in that
  number's own unit as the server sends it, so the card is drawn exactly as
  the linked tile will be. Nothing is asked of the server for it.
  */
  sample?: ReadySample;
}

/**
The numbers of a made-up answer, as the server would send them: 74 and "of
the way" for a share, 4250 for a balance. The unit is the output's own.
*/
export interface ReadySample {
  value: number;
  of?: number;
  words?: string;
  status?: OutputStatus;
}

/**
The one field of its number a ready tile asks for on adding it.
*/
export interface ReadyAsk {
  /**
  The output field, by key: "account".
  */
  field: string;
  /**
  The question: "Which account?".
  */
  question: string;
  /**
  Only the choices with one of these tags: a savings goal is a "pot".
  */
  tags?: readonly string[];
}

/**
Declares a ready tile. The shape is checked here so a manifest reads as
plain data.
*/
export function defineReadyTile(tile: ReadyTile): ReadyTile {
  return tile;
}

/**
The settings a ready tile is added with: for the person it is for when it is
one person's, and with the choice made when it asks for one.
*/
export function readySettings(tile: ReadyTile, made: { personId?: number; choice?: string }) {
  let ask = tile.follows.ask;
  if (made.personId !== undefined) ask = { ...ask, personId: made.personId };
  if (tile.asks && made.choice !== undefined) {
    ask = { ...ask, picked: { ...ask.picked, [tile.asks.field]: [made.choice] } };
  }
  return { ...tile.settings, [tile.follows.field]: ask };
}

/**
What is wrong with the ready tiles in a list of modules, one sentence each;
none when they are all as they should be. A ready tile carries its module's
id, and names a widget some module in the list brings, that a parent may add
more than once, at a size it allows, with a follow field where the number
goes.
*/
export function readyTileProblems(modules: readonly Module[]): readonly string[] {
  const widgets = new Map(
    modules.flatMap((module) => module.widgets ?? []).map((widget) => [widget.id, widget]),
  );
  const problems: string[] = [];
  for (const module of modules) {
    const tiles = module.readyTiles ?? [];
    for (const tile of tiles) {
      const named = `The ready tile "${tile.id}"`;
      if (!tile.id.startsWith(`${module.id}.`)) {
        problems.push(`${named} is not named after its module "${module.id}"`);
      }
      const widget = widgets.get(tile.widget);
      if (!widget) {
        problems.push(`${named} is a "${tile.widget}", which no module brings`);
        continue;
      }
      if (!widget.isRepeatable) {
        problems.push(`${named} is a "${tile.widget}", which goes on a board only once`);
      }
      if (!widget.sizes.includes(tile.size)) {
        problems.push(`${named} is a "${tile.widget}" at ${tile.size}, which it does not allow`);
      }
      if (tile.asks && tile.isPersonal === true) {
        problems.push(`${named} asks for a choice and which of you, and may ask only one`);
      }
      const { field } = tile.follows;
      if (widget.fields.every((each) => each.key !== field || each.kind !== 'follow')) {
        problems.push(
          `${named} follows into "${field}", which is not a follow field of its widget`,
        );
      }
    }
  }
  return problems;
}
