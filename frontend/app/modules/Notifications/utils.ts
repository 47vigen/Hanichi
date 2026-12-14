import {toFaNumber} from '@utils/number';

export const formatUnreadBadge = (count: number): string =>
  count > 99 ? `${toFaNumber(99)}+` : toFaNumber(count);
