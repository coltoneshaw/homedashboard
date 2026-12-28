/**
How a list of posters fills its room: the rows, the poster height (its width is
two thirds of it) and the columns, chosen to show the most posters.
*/
export interface PosterPlan {
  rows: number;
  columns: number;
  /**
  The picture's height in px; a card is this and its caption.
  */
  posterHeight: number;
  /**
  A row's height in px: the picture and the caption.
  */
  rowHeight: number;
  /**
  How many posters are drawn; a cell after them says how many were left out.
  */
  shown: number;
  hasMore: boolean;
  /**
  Whether a cell is twice a picture wide or more, so a card lays its words
  beside its picture (FitCard) instead of under it.
  */
  isBeside: boolean;
  /**
  Whether the columns spread to both edges. Few posters in a wide room keep
  their gap instead, so no gap is wider than about one poster.
  */
  isSpread: boolean;
}

/**
The room a list of posters has and what each card needs besides its picture.
*/
interface PosterRoom {
  width: number;
  height: number;
  gap: number;
  /**
  A card's height with no picture: its caption.
  */
  caption: number;
  /**
  The least a picture may be tall before a row is given up.
  */
  least: number;
}

/**
The least picture height for a type size: 5.5 em, so a poster is wide enough
for a title on two lines and its age on one, at the wall's type as at the
laptop's. Grown with the type, as the caption is.
*/
export function leastPicture(em: number): number {
  return 5.5 * em;
}

/**
Plans a list of `count` posters in `room`. Every row count that keeps each
picture at least `least` tall is tried; the one that shows the most posters
wins, and on a tie the fewest rows (the biggest posters). With cells to spare
the posters spread over the rows evenly. With posters left out the last cell
says how many, so a room with a row of posters never shows a bare count. A
room too short for one caption and the least picture shows the count alone.
*/
export function planPosters(room: PosterRoom, count: number): PosterPlan {
  const { width, height, gap, caption, least } = room;
  // A room not laid out yet (no width or height) shows every poster, as a list with no height does.
  if (width <= 0 || height <= 0) {
    return {
      rows: 1,
      columns: 1,
      posterHeight: 0,
      rowHeight: height,
      shown: count,
      hasMore: false,
      isBeside: false,
      isSpread: false,
    };
  }
  // Too short for one caption and the least picture: no poster would be whole,
  // so the list says how many there are, as a list with room for no row does.
  if (height < caption + least) {
    const side = planBeside(room, count);
    if (side) return side;
    return {
      rows: 1,
      columns: 1,
      posterHeight: 0,
      rowHeight: height,
      shown: 0,
      hasMore: count > 0,
      isBeside: false,
      isSpread: false,
    };
  }
  const most = Math.max(1, Math.floor((height + gap) / (caption + least + gap)));
  let best: PosterPlan | undefined;
  for (let rows = 1; rows <= most; rows++) {
    const rowHeight = (height - (rows - 1) * gap) / rows;
    // A picture never wider than the room: in a narrow room it steps down.
    const tallest = Math.max(0, Math.min(rowHeight - caption, (width * 3) / 2));
    const across = Math.floor((width + gap) / ((tallest * 2) / 3 + gap));
    // A row of one cell would leave the rest unsaid: with more than one poster
    // it keeps two, steps the pictures down to fit them, and so shows two
    // posters or a poster and "+N more".
    const isAlone = across < 2 && count > 1;
    let columns = isAlone ? 2 : Math.max(1, across);
    let posterHeight = isAlone ? Math.min(tallest, ((width + gap) / 2 - gap) * 1.5) : tallest;
    // Every poster in the rows, by stepping the pictures down a little to fit them: a row is filled
    // before the next starts, and the pictures stay as tall as they can.
    const fitColumns = Math.ceil(count / rows);
    if (!isAlone && count > 1 && rows * columns < count && fitColumns > columns) {
      const fitHeight = Math.min(tallest, ((width + gap) / fitColumns - gap) * 1.5);
      if (fitHeight >= least && fitHeight >= tallest * 0.5) {
        columns = fitColumns;
        posterHeight = fitHeight;
      }
    }
    const cells = rows * columns;
    const hasMore = count > cells && cells > 1;
    const shown = hasMore ? cells - 1 : Math.min(count, cells);
    if (
      best &&
      (shown < best.shown || (shown === best.shown && posterHeight <= best.posterHeight + 1))
    )
      continue;
    // Rows are filled first; the last may be short.
    const spread = hasMore ? columns : Math.min(columns, shown);
    // A cell twice a picture wide or more lays the words beside the picture.
    const cell = (width - (spread - 1) * gap) / spread;
    const isBeside = posterHeight > 0 && cell >= (posterHeight * 4) / 3;
    // Words beside the picture take no height, so the picture takes the whole
    // row, never more than half its cell wide.
    if (isBeside) posterHeight = Math.min(rowHeight, (cell * 3) / 4);
    const wide = posterHeight * (2 / 3);
    const isSpread = hasMore || spread < 2 || (width - spread * wide) / (spread - 1) <= wide;
    best = { rows, columns: spread, posterHeight, rowHeight, shown, hasMore, isBeside, isSpread };
  }
  return (
    best ?? {
      rows: 1,
      columns: 1,
      posterHeight: 0,
      rowHeight: height,
      shown: 0,
      hasMore: false,
      isBeside: false,
      isSpread: false,
    }
  );
}

/**
A room too short for a picture over its caption but tall enough for the least
picture: one row with the words beside each picture, as wide cells allow.
*/
function planBeside(room: PosterRoom, count: number): PosterPlan | undefined {
  const { width, height, gap, least } = room;
  const posterHeight = Math.min(height, (width * 3) / 2);
  if (posterHeight < least) return undefined;
  // A cell is the picture and words twice as wide: twice the picture's height, so a title has room.
  const cellWidth = posterHeight * 2;
  const across = Math.floor((width + gap) / (cellWidth + gap));
  // One cell alone would drop the rest without a count: fall back to the count.
  if (across < 1 || (across < 2 && count > 1)) return undefined;
  const hasMore = count > across && across > 1;
  const shown = hasMore ? across - 1 : Math.min(count, across);
  return {
    rows: 1,
    columns: Math.min(across, hasMore ? across : Math.max(1, shown)),
    posterHeight,
    rowHeight: height,
    shown,
    hasMore,
    isBeside: true,
    isSpread: false,
  };
}
