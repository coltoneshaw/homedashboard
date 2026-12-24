import { BoardPage } from '@/shared/board';
import { houseBoard } from './houseBoard';

/**
The House screen, a board on what Home Assistant says: a switch per room, scenes
that set the whole house in one tap, what each speaker is playing, the
cameras, and the things a family checks on the way out or up to bed.
*/
export function HousePage() {
  return <BoardPage board={houseBoard.key} defaults={houseBoard.defaults} title="House" />;
}
