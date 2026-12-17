/**
 * Zopn brand geometry — brand guidelines v5 (ZOPN-8687).
 *
 * Two shapes. The star: four straight strokes through one centre, 45° apart,
 * eight equal arms with flat ends cut on one circle. The wordmark (G2): drawn
 * centre-lines with a constant stroke, and the star as the dot on its i. Lifted
 * out on its own, that star is the icon. Units are the 100×100 star grid unless
 * stated otherwise; do not tweak these numbers by eye, they are the spec.
 *
 * After changing anything here, run `pnpm generate:brand` (scripts/brand/README.md):
 * the icons, favicons, OG image, README logos, the mobile wordmark and the CLI
 * login page are all generated from this file.
 */

const r3 = (n: number) => Math.round(n * 1000) / 1000;

// ---------- star: arms on the R 50 circle, centre (50, 50) ----------
/** Standalone stroke: lighter than the wordmark's 16, because eight arms pile ink at the centre. */
export const STAR_STROKE = 11;
/** Large surface graphics (bleed, rows) use a thinner stroke. */
export const STAR_GRAPHIC_STROKE = 9;
/** Arm angles in degrees, clockwise from 12 o'clock. */
export const STAR_ARM_ANGLES = [-90, -45, 0, 45, 90, 135, 180, 225] as const;

/**
 * One arm pointing right, from `r0` out to the circle, stroke `t`. Rotate it by
 * an entry of STAR_ARM_ANGLES about (50, 50). Its bounding box starts at the
 * centre, so `transform-origin: 0% 50%` with `transform-box: fill-box` grows it
 * out of the centre.
 */
export function starArmPath(t: number, r0 = 0): string {
  const h = t / 2;
  const x1 = 50 + Math.sqrt(50 * 50 - h * h);
  return `M${r3(50 + r0)} ${r3(50 - h)}H${r3(x1)}A50 50 0 0 1 ${r3(x1)} ${r3(50 + h)}H${r3(50 + r0)}Z`;
}

/**
 * The whole star as one filled path, stroke `t` in grid units. `cx`/`cy`/`R`
 * place it elsewhere at radius R; the stroke scales with it.
 */
export function starPath(t = STAR_STROKE, cx = 50, cy = 50, R = 50): string {
  const k = R / 50;
  const h = (t / 2) * k;
  const along = Math.sqrt(R * R - h * h);
  const pt = (a: number, x: number, y: number) => {
    const c = Math.cos((a * Math.PI) / 180);
    const s = Math.sin((a * Math.PI) / 180);
    return `${r3(cx + x * c - y * s)} ${r3(cy + x * s + y * c)}`;
  };
  return STAR_ARM_ANGLES.map(
    (a) => `M${pt(a, 0, -h)}L${pt(a, along, -h)}A${r3(R)} ${r3(R)} 0 0 1 ${pt(a, along, h)}L${pt(a, 0, h)}Z`,
  ).join("");
}

// ---------- icon: the star on a rounded tile ----------
export const ICON_TILE_RADIUS = 22.5;
/** At 24px and below the star grows and thickens so every arm keeps two pixels. */
export const ICON_SMALL_MAX_PX = 24;

export interface IconStar {
  /** The star's share of the tile width. */
  scale: number;
  /** Stroke in the star's own grid. */
  stroke: number;
}

/** The star inside a tile (`square`) or avatar disc (`circle`) at a rendered size. */
export function iconStar(sizePx: number | undefined, shape: "square" | "circle" = "square"): IconStar {
  const small = sizePx == null || sizePx <= ICON_SMALL_MAX_PX;
  if (shape === "circle") return small ? { scale: 0.64, stroke: 16 } : { scale: 0.56, stroke: 10 };
  return small ? { scale: 0.7, stroke: 16 } : { scale: 0.6, stroke: 10 };
}

/** Centres a star of the given scale on the 100×100 tile. */
export function iconStarTransform(scale: number): string {
  const off = r3(50 - 50 * scale);
  return `translate(${off} ${off}) scale(${scale})`;
}

// ---------- wordmark (G2): stroke 16, arch 62, x-height 76, ascender 30 ----------
export const WORDMARK_STROKE = 16;
/**
 * The star on the i: radius 16, centre 23 above the x-height, so its top clears
 * the l by 9 and its bottom clears the stem by 7. Stroke 18 in its own grid
 * (0.36× the letters) — the standalone 11 would vanish at this size.
 */
export const WORDMARK_STAR = { r: 16, cy: -23, stroke: 18 } as const;

export interface WordmarkLetter {
  /** Centre-line, stroked at WORDMARK_STROKE. */
  d: string;
  /** Filled star path (the i only). */
  star?: string;
}

function buildWordmark() {
  const t = WORDMARK_STROKE;
  const W = 62;
  const X = 76;
  const asc = 30;
  // p drops below the baseline by the same 30 the ascender rises above the
  // x-height; multica had no descenders, so the descender mirrors the ascender.
  const desc = 30;
  const gap = 12;
  const r = (W - t) / 2;
  const a = t / 2;
  const cy1 = a + r;
  const cy2 = X - a - r;
  const A = (x1: number, y1: number) => `A${r3(r)} ${r3(r)} 0 0 1 ${r3(x1)} ${r3(y1)}`;
  // The round bowl shared by o and p: a closed centre-line stadium whose caps
  // reach the x-height and the baseline, its left edge a vertical at x + a.
  const bowl = (x: number) => `M${r3(x + a)} ${r3(cy1)}${A(x + a + 2 * r, cy1)}V${r3(cy2)}${A(x + a, cy2)}Z`;
  const glyphs: Record<string, [number, (x: number) => string, ((x: number) => string)?]> = {
    // z: the one angular letter — top bar, diagonal down-left, bottom bar, its
    // bars centred a half-stroke in from the x-height and the baseline.
    z: [W, (x) => `M${r3(x + a)} ${a}H${r3(x + W - a)}L${r3(x + a)} ${r3(X - a)}H${r3(x + W - a)}`],
    // o: the plain bowl.
    o: [W, bowl],
    // p: the bowl on a stem that runs from the x-height down through the baseline
    // to the descender, and the star crowning that stem where the i once wore it.
    p: [W, (x) => `M${r3(x + a)} 0V${r3(X + desc)}${bowl(x)}`, (x) => starPath(WORDMARK_STAR.stroke, x + a, WORDMARK_STAR.cy, WORDMARK_STAR.r)],
    // n: a single arch — the left half of the m.
    n: [W, (x) => `M${r3(x + a)} ${X}V${r3(cy1)}${A(x + a + 2 * r, cy1)}V${X}`],
  };
  // Optical kerning: round-to-round pairs run loose at the default spacing, so
  // they tighten a touch. First cut; retune against the rendered preview.
  const kern: Record<string, number> = { zo: 0.9, op: 0.9, pn: 0.9 };
  const word = "zopn";
  const letters: WordmarkLetter[] = [];
  let x = 0;
  for (let k = 0; k < word.length; k++) {
    const glyph = glyphs[word[k]!];
    if (!glyph) throw new Error(`zopn-brand: no glyph for "${word[k]}" in word "${word}"`);
    const [w, d, star] = glyph;
    letters.push({ d: d(x), star: star?.(x) });
    x += w;
    if (k < word.length - 1) x += gap * (kern[word[k]! + word[k + 1]!] ?? 1);
  }
  const top = Math.min(-asc, WORDMARK_STAR.cy - WORDMARK_STAR.r) - 0.5;
  return { letters, viewBox: `0 ${r3(top)} ${r3(x)} ${r3(X + desc - top)}` };
}

export const WORDMARK = buildWordmark();
