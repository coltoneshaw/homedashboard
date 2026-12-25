/** One fault the page measure found: the tile's heading and what is wrong, in a line. */
export interface LayoutFault {
  tile: string;
  fault: string;
}
export function measure(): { faults: LayoutFault[]; tiles: number };
export function measureDock(): LayoutFault[];
export function measureEmptyPages(): LayoutFault[];

export function isAtRest(): boolean;
