import {
  Box,
  Group,
  Indicator,
  Popover,
  Stack,
  UnstyledButton,
  VisuallyHidden,
} from '@mantine/core';
import {
  IconAlertTriangle,
  IconArrowsMaximize,
  IconClock,
  IconClockOff,
  IconEyeOff,
  IconInfoCircle,
} from '@tabler/icons-react';
import type { PaperProps } from '@mantine/core';
import { use, useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode, RefObject } from 'react';
import { Badge } from '../base/Badge';
import { Icon } from '../base/Icon';
import { Text } from '../base/Text';
import { Panel } from '../base/Panel';
import { IconButton } from '../base/IconButton';
import { pick } from '../internal/pick';
import { afterFonts } from './afterFonts';
import { measureAfter, measureInSteps } from './measureQueue';
import classes from './Tile.module.css';
import headingClasses from './TileLabel.module.css';
import { TilePlaceContext } from './fittedSize';
import { TileClaimContext, TileFrameContext } from './tileFrame';
import { tileSpan } from './tileSize';
import type { TileSize } from './tileSize';

const variants = {
  plain: 'surface',
  quiet: 'lane',
  dark: 'contrast',
  night: 'night',
  sun: 'accent',
  empty: 'dashed',
  group: 'group',
} as const;

// A picture is drawn on the dark surface, a color as a fill, else the tone's own kind.
function surfaceOf(isPictured: boolean, isColored: boolean, tone: keyof typeof variants) {
  if (isPictured) return 'contrast';
  if (isColored) return 'fill';
  return variants[tone];
}

interface TileProperties extends Pick<PaperProps, 'h'> {
  /**
  The small capital label at the top: "Everyone's day". Left out, the
  controls (actions, info, open) still sit at the top right on their own.
  */
  label?: string;
  /**
  What the tile is called in its controls: "Move Read 20 books earlier".
  Left out, the label.
  */
  name?: string;
  /**
  A quiet hint opposite the label: "Tap to tick".
  */
  hint?: string;
  /**
  The background. plain: white with the outline. quiet: a soft panel with no
  outline, for supporting detail. dark: the one loud tile on a screen. sun:
  the family yellow, for today or tonight. empty: dashed, nothing here yet.
  group: no surface of its own, for a tile that is a label over other tiles.
  */
  tone?: keyof typeof variants;
  /**
  A person's color as the background, for a tile that belongs to them. Wins over tone.
  */
  color?: string;
  /**
  A picture that fills the whole tile, edge to edge: the address of an image.
  The label and what is in the tile sit at its foot on the theme's dark shade,
  which keeps the words legible on any picture. Wins over tone and color. A
  picture that does not load leaves the tile as its tone draws it.
  */
  picture?: string;
  /**
  Told when the picture does not load, so the caller can draw what it shows
  without one.
  */
  onPictureFail?: () => void;
  /**
  Lifts the tile with the hard shadow. One or two per screen.
  */
  isRaised?: boolean;
  /**
  A small dot in the family's color before the label: this tile is the
  whole family's, drawn light instead of filled. The fill is for the tile that leads.
  */
  hasFamilyDot?: boolean;
  /**
  Opens the full-screen version of this tile. Shows the expand button by
  the label; give the tile a label so the button has something to name.
  */
  onOpen?: () => void;
  /**
  A notification: how many things need attention that the tile does not
  already show. Not a tally of rows listed right there. Above zero shows
  the coral dot on its corner.
  */
  count?: number;
  /**
  What the count is of, read out with it: "to buy" gives "2 to buy".
  */
  countLabel?: string;
  /**
  The tile's shape inside a TileGrid, in cells across by cells down: "1x1"
  is one cell, "2x2" is two by two, "6x1" is a whole row of the wall.
  Outside a TileGrid it does nothing. On a board the board decides, and this is ignored.
  */
  size?: TileSize;
  /**
  What the marks and shades on the tile mean. Shows an info button in the
  label row that opens it; the tile itself carries no key.
  */
  info?: ReactNode;
  /**
  Small controls at the end of the label row, such as a settings button.
  */
  actions?: ReactNode;
  /**
  The tile is as tall as what is in it, and a board's row grows to hold it, for
  a tile whose content folds with its width (the week's day cards).
  */
  isGrowing?: boolean;
  /**
  Makes the whole tile one target: pressing anywhere on it does this. Buttons and links inside keep their own action. Say what it does in `pressLabel`.
  */
  onPress?: () => void;
  /**
  What the whole-tile target is called to a screen reader: "Open the recipe for Tacos".
  */
  pressLabel?: string;
  children: ReactNode;
}

/**
Whether what is in a tile is taller than its box, measured again when the
box or any part in it changes size: a tile on a board then fades out at its
foot, so a list never ends on a line cut through the middle.
*/
function useOverflow(isPlaced: boolean) {
  const body = useRef<HTMLDivElement>(null);
  const [isOver, setIsOver] = useState(false);
  useLayoutEffect(() => {
    const box = body.current;
    if (!box || !isPlaced) return undefined;
    // Every read is after the commit with the other measurers (measureAfter):
    // what asks while one is waiting is answered by it.
    let isStopped = false;
    let isPending = false;
    const read = () => {
      if (isPending || isStopped) return;
      isPending = true;
      measureAfter(() => {
        isPending = false;
        if (isStopped) return undefined;
        const isOverNow = box.scrollHeight > box.clientHeight + 1;
        return () => {
          setIsOver(isOverNow);
        };
      });
    };
    const sizes = new ResizeObserver(read);
    const watch = () => {
      sizes.disconnect();
      sizes.observe(box);
      for (const part of box.children) sizes.observe(part);
    };
    watch();
    read();
    const parts = new MutationObserver(watch);
    parts.observe(box, { childList: true });
    // A floor or a grow mark set deep inside can end an overflow without
    // changing the size of anything watched above: read again.
    const marks = new MutationObserver(read);
    marks.observe(box, {
      subtree: true,
      attributes: true,
      attributeFilter: ['style', 'data-grows'],
    });
    // A picture or a font that arrives late changes what is inside without
    // changing the size of anything watched: read again when one loads.
    // Old tablets may have no font loading interface.
    const fonts = 'fonts' in document ? document.fonts : undefined;
    box.addEventListener('load', read, { capture: true });
    fonts?.addEventListener('loadingdone', read);
    return () => {
      isStopped = true;
      sizes.disconnect();
      parts.disconnect();
      marks.disconnect();
      box.removeEventListener('load', read, { capture: true });
      fonts?.removeEventListener('loadingdone', read);
    };
  }, [isPlaced]);
  return { body, isOver: isPlaced && isOver };
}

/**
Draws `label` again, hidden and unclamped, `width` wide with `words` in it,
beside the label. Read it with `sizeOf`, then take it away.
*/
function drawLabel(label: HTMLElement, width: number, words: string | null): HTMLElement | null {
  const copy = label.cloneNode(false);
  if (!(copy instanceof HTMLElement)) return null;
  copy.textContent = words;
  copy.style.cssText = `position:absolute;visibility:hidden;display:block;width:${String(width)}px;-webkit-line-clamp:none;`;
  label.after(copy);
  return copy;
}

/**
The height of a drawn copy, and whether a word of it is wider than `width`.
*/
function sizeOf(copy: HTMLElement | null | undefined, width: number) {
  return copy
    ? { height: copy.scrollHeight, isWide: copy.scrollWidth > width + 1 }
    : { height: 0, isWide: false };
}

/**
How many lines a drawn size takes, its words whole, against the height of one
line (a single letter).
*/
function linesIn(drawn: { height: number; isWide: boolean }, line: number): number {
  // A word wider than the width does not fit at any count of lines.
  if (drawn.isWide) return Infinity;
  return line > 0 ? Math.round(drawn.height / line) : 1;
}

/**
Whether the label needs more than its two lines beside the controls. Off a
board it then has the row to itself and the controls go under it: a title is
never cut. On a board a row is room a list needs: it takes the row only when
that costs no more lines than two beside the controls; else the controls stay
beside it and it shows the words that fit two lines and an ellipsis (short),
never a word cut; its whole words stay its accessible name and show on hover. Measured at the width it
would have beside them, so moving them does not change the answer. Every label
drawn in one commit is measured together (`measureInSteps`): the copies of
all of them are drawn, then all are read.
*/
function useLabelFit(header: RefObject<HTMLDivElement | null>, text: string | undefined) {
  const [fit, setFit] = useState<{ isAlone: boolean; short?: string }>({ isAlone: false });
  useLayoutEffect(() => {
    const box = header.current;
    if (!box) return undefined;
    let isStopped = false;
    let isPending = false;
    let copies: (HTMLElement | null)[] = [];
    const clear = () => {
      for (const copy of copies) copy?.remove();
      copies = [];
    };
    const settle = (next: { isAlone: boolean; short?: string }) => {
      setFit((was) => (was.isAlone === next.isAlone && was.short === next.short ? was : next));
    };
    const words = (text ?? '').split(' ');
    const tries = words.map((_, at) => `${words.slice(0, words.length - at).join(' ')}…`).slice(1);
    // What the first read found; undefined ends the job.
    let seen:
      | {
          label: HTMLElement;
          beside: number;
          width: number;
          isOnBoard: boolean;
          hasControls: boolean;
          isLong: boolean;
        }
      | undefined;
    // What the last read decided, set when the copies are put away.
    let settled: { isAlone: boolean; short?: string } | undefined;
    const isLive = () => !isStopped && box.isConnected;
    const ask = () => {
      if (isPending || isStopped) return;
      isPending = true;
      seen = undefined;
      settled = undefined;
      measureInSteps(
        // Nothing to write first: the steps of every job alternate writing and
        // reading in step with the lists' floors (useFloor), so a step of
        // reads never follows a write in the same step.
        () => undefined,
        // Read the label, its controls and the room beside them.
        () => {
          isPending = false;
          if (!isLive()) return;
          const label = box.firstElementChild;
          const controls = label?.nextElementSibling;
          if (!(label instanceof HTMLElement) || !(controls instanceof HTMLElement)) return;
          const gap = Number(getComputedStyle(box).columnGap.replace('px', '')) || 0;
          seen = {
            label,
            beside: box.clientWidth - controls.offsetWidth - gap,
            width: box.clientWidth,
            isOnBoard: box.closest('[data-board]') !== null,
            hasControls: controls.offsetWidth > 0,
            isLong: false,
          };
        },
        // Draw a line and the text beside the controls.
        () => {
          if (!seen || !isLive()) return;
          if (!seen.hasControls) {
            settle({ isAlone: false });
            seen = undefined;
            return;
          }
          copies = [
            drawLabel(seen.label, seen.beside, 'M'),
            drawLabel(seen.label, seen.beside, text ?? ''),
          ];
        },
        // Read them.
        () => {
          if (!seen || !isLive()) return;
          const [line, drawn] = copies;
          seen.isLong = linesIn(sizeOf(drawn, seen.beside), sizeOf(line, seen.beside).height) > 2;
        },
        // Put them away. A label that is not long, or off a board, is settled;
        // else draw it again as it would be with the row to itself and each
        // shortening of it beside the controls.
        () => {
          clear();
          if (!seen || !isLive()) return;
          if (!seen.isLong || !seen.isOnBoard) {
            settle({ isAlone: seen.isLong });
            seen = undefined;
            return;
          }
          const { label, beside, width } = seen;
          copies = [
            drawLabel(label, beside, 'M'),
            drawLabel(label, width, 'M'),
            drawLabel(label, width, text ?? ''),
            ...tries.map((tried) => drawLabel(label, beside, tried)),
          ];
        },
        // Read them.
        () => {
          if (!seen || !isLive()) return;
          const { beside, width } = seen;
          const [lineBeside, lineRow, row, ...shortened] = copies;
          const besideLine = sizeOf(lineBeside, beside).height;
          const isRowCheap = linesIn(sizeOf(row, width), sizeOf(lineRow, width).height) + 1 <= 2;
          // The most whole words that fit two lines with the ellipsis; at least the first.
          const kept = isRowCheap
            ? undefined
            : tries.find((_, at) => linesIn(sizeOf(shortened[at], beside), besideLine) <= 2);
          settled = { isAlone: !kept, ...(kept && { short: kept }) };
        },
        // Put them away and settle.
        () => {
          clear();
          if (seen && settled && isLive()) settle(settled);
          seen = undefined;
          settled = undefined;
        },
      );
    };
    const observer = new ResizeObserver(ask);
    observer.observe(box);
    ask();
    const stop = afterFonts(ask);
    return () => {
      isStopped = true;
      clear();
      observer.disconnect();
      stop();
    };
  }, [header, text]);
  return fit;
}

/**
Whether the label has all its words on one line with the hint beside it.
When it does not, the hint is the first thing to go: then the label wraps.
*/
function useHintRoom(hint: string | undefined) {
  const header = useRef<HTMLDivElement>(null);
  const [state, setState] = useState({ hint, isDropped: false });
  // A new hint is tried beside the title again.
  const isDropped = state.hint === hint && state.isDropped;
  const width = useRef(0);
  useLayoutEffect(() => {
    const box = header.current;
    if (!box) return undefined;
    const observer = new ResizeObserver(() => {
      if (box.clientWidth === width.current) return;
      width.current = box.clientWidth;
      setState({ hint, isDropped: false });
    });
    observer.observe(box);
    const stop = afterFonts(() => {
      setState({ hint, isDropped: false });
    });
    return () => {
      observer.disconnect();
      stop();
    };
  }, [hint]);
  useLayoutEffect(() => {
    const box = header.current;
    const label = box?.firstElementChild;
    if (!hint || isDropped || !(label instanceof HTMLElement)) return;
    // Measured on one line: a label that has to wrap has no room for the hint,
    // and nor has a head whose controls went under the label, or a hint cut short.
    const controls = label.nextElementSibling;
    const isUnder = () =>
      controls instanceof HTMLElement &&
      controls.offsetTop > label.offsetTop + label.offsetHeight / 2;
    label.style.setProperty('white-space', 'nowrap');
    // On one line the controls may move under the label instead of the label overflowing.
    const isCramped = label.scrollWidth > label.clientWidth || isUnder();
    label.style.removeProperty('white-space');
    const isWrapped = isUnder();
    const words = controls?.firstElementChild;
    const isHintCut = words instanceof HTMLElement && words.scrollWidth > words.clientWidth;
    if (isCramped || isWrapped || isHintCut) setState({ hint, isDropped: true });
  }, [state, hint, isDropped]);
  return { header, hint: isDropped ? undefined : hint };
}

/**
The container every area of a wall screen sits in. It owns the outside:
the outline, the background, the shape, and the coral count that says
something in it still needs doing. What goes inside is up to the content.
*/
export function Tile({
  label,
  name = label ?? 'this tile',
  hint,
  tone = 'plain',
  color,
  picture,
  onPictureFail,
  isRaised = false,
  hasFamilyDot = false,
  onOpen,
  count: ownCount = 0,
  countLabel = 'to do',
  size: ownSize,
  info,
  actions,
  h = '100%',
  isGrowing = false,
  onPress,
  pressLabel,
  children,
}: TileProperties) {
  const frame = use(TileFrameContext);
  // Tells the board's place that a Tile is drawn here (see `TileClaim`).
  const claim = use(TileClaimContext);
  useLayoutEffect(() => claim?.(), [claim]);
  // Its place on a fitted board, written on its box for the grid (TileGrid).
  const place = use(TilePlaceContext);
  const { body, isOver } = useOverflow(frame !== undefined);
  const { header, hint: roomyHint } = useHintRoom(hint);
  const { isAlone: isLabelAlone, short: shortLabel } = useLabelFit(header, label);
  const [broken, setBroken] = useState<string>();
  if (frame?.isEmbedded) {
    return (
      <TileFrameContext value={undefined}>
        <Stack gap="md" flex={1}>
          {children}
        </Stack>
      </TileFrameContext>
    );
  }
  const isPictured = picture !== undefined && picture !== broken;
  const arranging = frame?.arranging;
  // The picked tile's own controls take its top right corner, so what is usually there steps aside.
  const isPicked = arranging?.drag['data-picked'] === true;
  // A tile that is off right now, by its times or by the server's answer, stays on the page
  // while arranging, faded, whatever it is otherwise.
  const isOff = frame?.when?.isOff === true || frame?.shown?.isHidden === true;
  const surface = surfaceOf(isPictured, Boolean(color), tone);
  const count = ownCount + (frame?.noticed ?? 0);
  const size = frame?.size ?? ownSize;
  const hasTools = [onOpen, roomyHint, info, actions, frame?.when, frame?.shown].some(Boolean);
  const tools = (
    <Group
      gap="sm"
      wrap="nowrap"
      flex="0 1 auto"
      miw={0}
      ml="auto"
      className={pick(classes, 'tools')}
      mod={{ aside: isPicked }}
    >
      {roomyHint ? (
        <Text size="sm" tone="quiet" truncate="end">
          {roomyHint}
        </Text>
      ) : null}
      {info ? (
        <Popover position="bottom-end" withArrow>
          <Popover.Target>
            <IconButton
              kind="ghost"
              my="calc(var(--mantine-spacing-sm) * -1)"
              label={`What the marks on ${name} mean`}
              icon={IconInfoCircle}
            />
          </Popover.Target>
          <Popover.Dropdown>{info}</Popover.Dropdown>
        </Popover>
      ) : null}
      {actions}
      {frame?.when ? (
        <Badge
          tone={frame.when.isOff ? 'plain' : 'family'}
          size="lg"
          leftSection={<Icon of={frame.when.isOff ? IconClockOff : IconClock} size="xs" />}
        >
          {frame.when.words}
        </Badge>
      ) : null}
      {frame?.shown ? (
        // Only while arranging, in the place of the switched off expand button and its size:
        // the controls keep their width, so the label fits as it does without it.
        <IconButton
          kind="ghost"
          my="calc(var(--mantine-spacing-sm) * -1)"
          label={frame.shown.words}
          className={pick(classes, 'above')}
          onClick={frame.shown.onOpen}
        >
          <Icon
            of={frame.shown.isHidden ? IconEyeOff : IconAlertTriangle}
            tone={frame.shown.isHidden ? 'quiet' : 'attention'}
          />
        </IconButton>
      ) : null}
      {onOpen && !frame?.shown ? (
        // Kept, and switched off, while arranging: a tile is the same size either way.
        <IconButton
          disabled={arranging !== undefined}
          kind="ghost"
          my="calc(var(--mantine-spacing-sm) * -1)"
          label={`Open ${name} full screen`}
          onClick={onOpen}
          icon={IconArrowsMaximize}
        />
      ) : null}
    </Group>
  );
  const panel = (
    <Panel
      p={isPictured || (tone === 'group' && !color) ? 0 : 'lg'}
      miw={0}
      h="100%"
      kind={surface}
      // On a board the surface is the tile's box: what does not fit is cut at its edge
      // and never drawn over the next tile or the note under it.
      className={[
        pick(classes, 'surface'),
        isPictured ? pick(classes, 'pictured') : undefined,
        frame ? pick(classes, 'placed') : undefined,
        // While arranging the whole tile is the pick: the press and its rules (a button above it) are off.
        onPress && !arranging ? pick(classes, 'pressable') : undefined,
      ]
        .filter(Boolean)
        .join(' ')}
      {...(color && !isPictured ? { bg: color } : {})}
      {...(isPictured ? { __vars: { '--tile-picture': `url(${JSON.stringify(picture)})` } } : {})}
      {...(isRaised && !isPictured && tone !== 'dark' && tone !== 'night' ? { shadow: 'md' } : {})}
    >
      {isPictured ? (
        // Drawn as the tile's background; this copy only says when it does not load.
        <img
          src={picture}
          alt=""
          hidden
          onError={() => {
            setBroken(picture);
            onPictureFail?.();
          }}
        />
      ) : null}
      {/* What is inside a tile is not in the board's place; only the tile is. */}
      <TileFrameContext value={undefined}>
        <Stack
          ref={body}
          gap="md"
          h={isPictured ? undefined : '100%'}
          miw={0}
          className={[pick(classes, 'body'), isPictured ? pick(classes, 'shaded') : undefined]
            .filter(Boolean)
            .join(' ')}
          mod={{ over: isOver }}
        >
          {label ? (
            // In a narrow tile the hint goes first, then the label wraps to a second
            // line. It is never cut inside a word: with less room than its longest
            // word, or than two lines need, the controls move under it and keep
            // their size. On a board they stay beside it and the label shows its
            // first words and an ellipsis (useLabelFit).
            <Group justify="space-between" wrap="wrap" miw={0} ref={header}>
              <Text
                component="h2"
                kind="label"
                phone="itemName"
                flex={isLabelAlone ? '1 1 100%' : '1 1 0'}
                lineClamp={2}
                mod={{ clamped: shortLabel !== undefined, dot: hasFamilyDot }}
                {...(shortLabel && { title: label, 'aria-label': label })}
                className={[pick(classes, 'label'), pick(headingClasses, 'heading')].join(' ')}
              >
                {shortLabel ?? label}
              </Text>
              {tools}
            </Group>
          ) : null}
          {!label && hasTools ? (
            // No label: the controls keep their place at the top right on their own.
            <Group justify="flex-end" miw={0}>
              {tools}
            </Group>
          ) : null}
          {onPress && !arranging ? (
            <UnstyledButton
              className={pick(classes, 'press')}
              aria-label={pressLabel ?? `Open ${name}`}
              onClick={onPress}
            />
          ) : null}
          {count > 0 ? <VisuallyHidden>{`${count} ${countLabel}`}</VisuallyHidden> : null}
          {arranging ? (
            // What is in a tile being arranged is not for pressing: the whole tile is the handle.
            <Box className={pick(classes, 'inert')} inert>
              {children}
            </Box>
          ) : (
            children
          )}
          {arranging?.controls(name)}
        </Stack>
      </TileFrameContext>
    </Panel>
  );
  return (
    <Indicator
      color="coral"
      label={count}
      disabled={count <= 0}
      // Above the tile's own controls (2), under the dock (the app layer, 100).
      zIndex={3}
      className={pick(classes, 'tile')}
      h={h}
      mod={{
        tile: true,
        sized: size !== undefined,
        grows: isGrowing,
        unscheduled: isOff,
        place: place === undefined ? undefined : String(place),
      }}
      {...(isGrowing ? { mih: 'min-content' } : {})}
      {...(size
        ? {
            __vars: {
              '--tile-cols': String(tileSpan(size).cols),
              '--tile-rows': String(tileSpan(size).rows),
            },
          }
        : {})}
      {...(frame?.id !== undefined && { 'data-tile-id': frame.id })}
      {...arranging?.drag}
    >
      {panel}
    </Indicator>
  );
}
