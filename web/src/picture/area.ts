// The arithmetic of frames in a picture. All numbers are fractions of its width and
// height, so it does not matter how large it is shown.
import type { Area } from '../api/types.ts';

export type Point = [x: number, y: number];

const PRESS = 0.01, // a smaller movement was meant as a press
  SPOT = 0.06; // the size of the frame that a press makes

const inside = (n: number) => Math.min(1, Math.max(0, n));
const short = (n: number) => Math.round(n * 1e4) / 1e4;

export const pointIn = (
  box: { left: number; top: number; width: number; height: number },
  x: number,
  y: number,
): Point => [
  inside((x - box.left) / box.width),
  inside((y - box.top) / box.height),
];

// around a point, and moved inwards at the edge of the picture
const spot = ([x, y]: Point): Area => {
  const from = (n: number) =>
    short(Math.min(1 - SPOT, Math.max(0, n - SPOT / 2)));
  return [from(x), from(y), SPOT, SPOT];
};

// one side of a frame: where it begins, and how long it is. A line has no height, and
// nobody would see it, so there is a least one.
function side(a: number, b: number): [from: number, length: number] {
  const from = short(Math.min(a, b, 1 - PRESS));
  return [from, short(Math.min(1 - from, Math.max(PRESS, Math.abs(a - b))))];
}
// the frame that is drawn from one point to another
export function between(a: Point, b: Point): Area {
  if (Math.abs(a[0] - b[0]) < PRESS && Math.abs(a[1] - b[1]) < PRESS)
    return spot(a);
  const [x, w] = side(a[0], b[0]),
    [y, h] = side(a[1], b[1]);
  return [x, y, w, h];
}

export const placeOf = ([x, y, w, h]: Area) => ({
  left: x * 100 + '%',
  top: y * 100 + '%',
  width: w * 100 + '%',
  height: h * 100 + '%',
});
