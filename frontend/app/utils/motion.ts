import type {CSSProperties} from 'react';

/** Inline style for `.motion-stagger` items: `style={stagger(index)}`. */
export const stagger = (index: number): CSSProperties => ({['--i' as string]: index});
