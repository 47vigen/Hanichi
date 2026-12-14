import {Fragment, type ReactNode} from 'react';

import {splitBidi} from '@utils/bidi';

export type BidiTextProps = {
  /** Mixed Persian/English text, usually from the API or the AI. */
  children: string | null | undefined;
  /** Rendered when the text is empty. */
  fallback?: ReactNode;
};

/**
 * Renders mixed Persian/English text correctly inside the RTL layout: the paragraph stays RTL,
 * and each English run is isolated in a `<bdi dir="ltr">` so nearby punctuation keeps its place.
 */
export const BidiText = ({children, fallback = null}: BidiTextProps) => {
  if (!children) return <>{fallback}</>;
  return (
    <>
      {splitBidi(children).map((segment, index) =>
        segment.ltr ? (
          <bdi key={index} dir="ltr">
            {segment.text}
          </bdi>
        ) : (
          <Fragment key={index}>{segment.text}</Fragment>
        )
      )}
    </>
  );
};
