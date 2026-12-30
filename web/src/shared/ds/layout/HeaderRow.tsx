import { Box } from '@mantine/core';
import { IconDots } from '@tabler/icons-react';
import { useEffect, useId, useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { IconButton } from '../base/IconButton';
import { pick } from '../internal/pick';
import { afterFonts } from './afterFonts';
import { foldFor, px } from './headerFold';
import { measureAfter } from './measureQueue';
import classes from './HeaderRow.module.css';

interface HeaderRowProperties {
  /**
  Where you are: the clock and the date, or the way back and the title. It
  keeps at least `room`, and its whole width while the controls can fold.
  */
  lead: ReactNode;
  /**
  The least room the lead needs, in rem.
  */
  room: number;
  /**
  What wants the household's attention (the bell and its count, an old
  page). It never folds.
  */
  says?: ReactNode;
  /**
  What the screen shows of itself and can spare (the sound pill). It stays
  in the row unless even alone it would leave the lead less than `room`,
  then folds into More last.
  */
  spare?: ReactNode;
  /**
  The screen's own keys: a parent's PIN, the lock. They fold into More with
  the page's actions.
  */
  status?: ReactNode;
  /**
  What can be done here, the page's own (Add goal). It stays in the row
  until the lead would get less than `room`, then folds into More too.
  */
  actions?: ReactNode;
  /**
  The controls: Arrange, a page's note, the screen's switches, Admin. They
  fold under one More button first, as soon as the lead would be cut.
  */
  tools?: ReactNode;
}

/**
The width of a row of things laid out one after the other, measured off the
things themselves, so it is the same whether they sit in a row or wrap in a menu.
*/
function rowWidth(box: HTMLElement | null, gap: number): number {
  if (!box) return 0;
  const parts = [...box.children].filter(
    (child): child is HTMLElement =>
      child instanceof HTMLElement && child.dataset['part'] === undefined && child.offsetWidth > 0,
  );
  const sum = parts.reduce((total, part) => total + part.offsetWidth, 0);
  return parts.length === 0 ? 0 : sum + gap * (parts.length - 1);
}

/**
How wide the lead is at its own width, read by laying it out so for a
moment, with its details shown (the row's cramped mark lifted) except those
matching `hide`.
*/
function naturalWidth(row: HTMLElement, lead: HTMLElement | null, hide?: string): number {
  if (!lead) return 0;
  const cramped = row.dataset['cramped'];
  delete row.dataset['cramped'];
  const hidden = hide === undefined ? [] : [...lead.querySelectorAll<HTMLElement>(hide)];
  for (const detail of hidden) detail.style.display = 'none';
  const { flex, width } = lead.style;
  lead.style.flex = 'none';
  lead.style.width = 'max-content';
  const natural = lead.offsetWidth;
  lead.style.flex = flex;
  lead.style.width = width;
  for (const detail of hidden) detail.style.removeProperty('display');
  if (cramped !== undefined) row.dataset['cramped'] = cramped;
  return natural;
}

/**
The top line of a screen, one row at every width: the lead, what the screen
says (never folded), what it can spare, its keys and the page's actions, then
the controls. The controls fold under one More button as soon as the lead
would be cut; the keys and the actions join them only when the lead would
get less than `room`; what it can spare last, when even alone it would
leave the lead less than `room`, so a title on a phone keeps its room with
someone signed in. Nothing wraps onto a second line, and a lead with less
room than it needs is cut at its own box.
*/
export function HeaderRow({
  lead,
  room,
  says,
  spare,
  status,
  actions,
  tools,
}: HeaderRowProperties) {
  const row = useRef<HTMLDivElement>(null);
  const leading = useRef<HTMLDivElement>(null);
  const told = useRef<HTMLDivElement>(null);
  const kept = useRef<HTMLDivElement>(null);
  const acting = useRef<HTMLDivElement>(null);
  const folding = useRef<HTMLDivElement>(null);
  const more = useRef<HTMLButtonElement>(null);
  const [fold, setFold] = useState<'none' | 'tools' | 'all' | 'status'>('none');
  const [cramped, setCramped] = useState<'none' | 'some' | 'all'>('none');
  const [isOpen, setIsOpen] = useState(false);
  const panelId = useId();
  const isFolded = fold !== 'none';
  const isActing = fold === 'none' || fold === 'tools';

  // Measured on size, on what is in the row changing and once the fonts are in,
  // not on every render. A clipped lead keeps its box when its words change or
  // its font swaps in, so neither moves a size: the text changes are watched
  // (React writes a sole text child in place) and the fonts are waited for.
  // The clock's minute is one read, and the same answer changes nothing.
  useLayoutEffect(() => {
    const line = row.current;
    if (!line) return undefined;
    let isStopped = false;
    let isPending = false;
    const measure = () => {
      isPending = false;
      if (isStopped || !line.isConnected) return;
      const gap = px(getComputedStyle(line).columnGap);
      const rem = px(getComputedStyle(document.documentElement).fontSize) || 16;
      const inner = px(getComputedStyle(folding.current ?? line).columnGap);
      const parts = {
        row: line.clientWidth,
        gap,
        room: room * rem,
        // A title's range (data-detail) goes before anything folds; one
        // marked data-detail="last" (Today's date) only after the controls.
        whole: naturalWidth(line, leading.current, '[data-detail]:not([data-detail="last"])'),
        says: told.current?.offsetWidth ?? 0,
        spare: kept.current?.offsetWidth ?? 0,
        actions: rowWidth(acting.current, inner),
        tools: rowWidth(folding.current, inner),
        // The More button before it is drawn: a md icon button.
        more: more.current?.offsetWidth ?? rem * 2.75,
      };
      const next = foldFor(parts);
      setFold(next);
      // What the lead gets once that has folded: its details show only if they fit whole.
      const beside = [
        parts.says,
        next === 'status' ? 0 : parts.spare,
        next === 'all' || next === 'status' ? 0 : parts.actions,
        next === 'none' ? parts.tools : parts.more,
      ].filter((width) => width > 0);
      const left =
        parts.row - beside.reduce((total, width) => total + width, 0) - gap * beside.length;
      const hasDetail =
        leading.current?.querySelector('[data-detail]') !== null && leading.current !== null;
      // The lead's details show only with half a rem to
      // spare: a lead that fits by a pixel would flip between forms with the
      // font's rendering, so the same size and data always give one answer.
      const canFit = (width: number) => width <= left - rem / 2;
      if (!hasDetail || parts.row <= 0 || canFit(naturalWidth(line, leading.current)))
        setCramped('none');
      else if (canFit(parts.whole)) setCramped('some');
      else setCramped('all');
    };
    // Every cause asks once; the queue reads after the commit with the other
    // measurers, so one batch of changes is one read.
    const read = () => {
      if (isPending || isStopped) return;
      isPending = true;
      measureAfter(() => {
        measure();
        return undefined;
      });
    };
    read();
    const sizes = new ResizeObserver(read);
    const watch = () => {
      sizes.disconnect();
      sizes.observe(line);
      for (const box of [
        leading.current,
        told.current,
        kept.current,
        acting.current,
        folding.current,
        more.current,
      ]) {
        if (!box) continue;
        sizes.observe(box);
        for (const child of box.children) sizes.observe(child);
      }
    };
    watch();
    const changes = new MutationObserver(() => {
      watch();
      read();
    });
    changes.observe(line, { childList: true, subtree: true, characterData: true });
    const stopFonts = afterFonts(read);
    return () => {
      isStopped = true;
      stopFonts();
      sizes.disconnect();
      changes.disconnect();
    };
  }, [room]);

  const isShown = isFolded && isOpen;
  useEffect(() => {
    if (!isShown) return undefined;
    const away = (event: PointerEvent) => {
      if (event.target instanceof Node && row.current?.contains(event.target)) return;
      setIsOpen(false);
    };
    const key = (event: KeyboardEvent) => {
      if (event.key !== 'Escape') return;
      setIsOpen(false);
      more.current?.focus({ preventScroll: true });
    };
    document.addEventListener('pointerdown', away);
    document.addEventListener('keydown', key);
    return () => {
      document.removeEventListener('pointerdown', away);
      document.removeEventListener('keydown', key);
    };
  }, [isShown]);

  const doing =
    status || actions ? (
      <Box ref={acting} className={pick(classes, 'actions')} data-part="actions">
        {status}
        {actions}
      </Box>
    ) : null;
  const saying = spare ? (
    <Box
      ref={kept}
      className={pick(classes, 'status')}
      {...(fold === 'status' && { 'data-part': 'status' })}
    >
      {spare}
    </Box>
  ) : null;
  return (
    <Box
      ref={row}
      className={pick(classes, 'row')}
      mod={{ folded: isFolded, cramped: cramped === 'none' ? false : cramped }}
    >
      <Box ref={leading} className={pick(classes, 'lead')}>
        {lead}
      </Box>
      {says ? (
        <Box ref={told} className={pick(classes, 'status')}>
          {says}
        </Box>
      ) : null}
      {fold === 'status' ? null : saying}
      {isActing ? doing : null}
      {isFolded ? (
        <IconButton
          ref={more}
          kind="soft"
          size="md"
          label="More controls"
          icon={IconDots}
          isActive={isOpen}
          aria-expanded={isOpen}
          aria-controls={panelId}
          className={pick(classes, 'more')}
          onClick={() => {
            setIsOpen((was) => !was);
          }}
        />
      ) : null}
      <Box
        ref={folding}
        id={panelId}
        className={pick(classes, 'tools')}
        mod={{ open: isShown }}
        {...(isFolded && { role: 'group', 'aria-label': 'More controls' })}
        onClick={(event) => {
          // A control used from More has done its job: the panel goes away. One that opens a
          // menu of its own keeps the panel, so the menu has its button to hang from.
          const used =
            event.target instanceof Element ? event.target.closest('button, a, input') : null;
          if (!isShown || !used || used.hasAttribute('aria-haspopup')) return;
          setIsOpen(false);
          // The control that had focus is about to be hidden: focus goes back to More, and a
          // phone page scrolled down stays where it was.
          more.current?.focus({ preventScroll: true });
        }}
      >
        {fold === 'status' ? saying : null}
        {isActing ? null : doing}
        {tools}
      </Box>
    </Box>
  );
}
