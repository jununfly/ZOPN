import { cn } from "../../lib/utils";
import { WORDMARK, WORDMARK_STROKE } from "../../lib/zopn-brand";

interface ZopnWordmarkProps extends React.ComponentProps<"svg"> {
  /**
   * Write the letters along their centre lines and spin the star onto the i
   * (M1, ~2s), starting after this many ms. Omit for the static mark.
   */
  writeDelayMs?: number;
  /** Accessible name; the drawn letters carry no text. */
  title?: string;
}

const LETTER_MS = 150;
// The star rides on the last letter (the p), so it spins on just after that
// letter is written, a hair ahead of the pen.
const STAR_AFTER_MS = (WORDMARK.letters.length - 1) * LETTER_MS + 60;

/**
 * The Zopn wordmark (G2 with the star on the i). Drawn, not typed — never
 * substitute a font. Colour follows `currentColor`; height follows `className`
 * (1em default), measured from the top of the star to the baseline.
 */
export function ZopnWordmark({
  writeDelayMs,
  title = "Zopn",
  className,
  ...props
}: ZopnWordmarkProps) {
  const write = writeDelayMs != null;
  return (
    <svg
      viewBox={WORDMARK.viewBox}
      role="img"
      aria-label={title}
      fill="none"
      stroke="currentColor"
      strokeWidth={WORDMARK_STROKE}
      className={cn("inline-block h-[1em] w-auto shrink-0 overflow-visible", className)}
      {...props}
    >
      {WORDMARK.letters.map((letter, i) => (
        <g key={i}>
          <path
            d={letter.d}
            pathLength={write ? 1 : undefined}
            className={write ? "zopn-write" : undefined}
            style={write ? { animationDelay: `${writeDelayMs + i * LETTER_MS}ms` } : undefined}
          />
          {letter.star ? (
            <path
              d={letter.star}
              fill="currentColor"
              stroke="none"
              className={cn("zopn-star", write && "zopn-star-in")}
              style={write ? { animationDelay: `${writeDelayMs + STAR_AFTER_MS}ms` } : undefined}
            />
          ) : null}
        </g>
      ))}
    </svg>
  );
}
