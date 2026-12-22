import { defineWidget, noSettings } from '@/shared/board';
import { StarBankTile } from './StarBankTile';

export const starBankWidget = defineWidget({
  id: 'chores.bank',
  name: 'Family stars',
  sizes: ['1x1', '2x1', '3x1'],
  parse: noSettings,
  Component: StarBankTile,
});
