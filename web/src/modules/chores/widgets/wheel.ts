import { defineSheet } from '@/shared/board';
import { WHEEL } from './ids';
import { WheelSheet } from './WheelSheet';

export const wheelSheet = defineSheet({ id: WHEEL, Component: WheelSheet });
