import { StarBank } from '@/shared/ds';
import { useStarBank } from '../starsStore';

/**
How many stars a spin of the wheel takes.
*/
const spinTarget = 12;

/**
The family's stars and how many more a spin takes.
*/
export function StarBankTile() {
  const { bank } = useStarBank();
  return <StarBank earned={bank} target={spinTarget} reward="a spin of the wheel" />;
}
