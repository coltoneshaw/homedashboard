import type { BoardSubject } from './frame';
import type { Widget } from './widget';

/**
What decides which widgets a board offers, wherever something is added to it.
*/
interface OfferRule {
  /**
  The widgets that may be added here, by id. Left out, every widget there is.
  */
  palette?: readonly string[];
  /**
  The one thing the board is for: a widget for one kind of thing is offered
  only when the subject is of that kind.
  */
  subject?: BoardSubject | undefined;
  /**
  True for a board that is the parents' own: only it is offered the widgets
  that are for the parents alone.
  */
  isParentsBoard?: boolean;
}

/**
Whether a widget may go on a board, by its palette, its subject and whose
board it is. The Arrange button's "Add a tile" and the board's "Add a widget"
square both ask this, so they offer the same widgets.
*/
export function offeredOn({ palette, subject, isParentsBoard = false }: OfferRule) {
  return (widget: Widget) =>
    (!palette || palette.includes(widget.id)) &&
    (widget.subject === undefined || widget.subject === subject?.kind) &&
    // A placement rule, not who sees what: a parents-only tile goes only on a
    // parents' board, so a parent arranging a kid's page adds nothing that page
    // would then leave out. Who may see a widget at all is the server's
    // (`widgets` on GET /modules); the registry already holds only those.
    (!widget.isParentsOnly || isParentsBoard);
}
