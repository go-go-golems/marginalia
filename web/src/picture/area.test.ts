import { expect, test } from 'vitest';
import { between, pointIn } from './area.ts';

test('a frame is the same from whatever corner it is drawn', () => {
  const corners = [
    [0.1, 0.2],
    [0.4, 0.2],
    [0.4, 0.6],
    [0.1, 0.6],
  ] as [number, number][];
  corners.forEach((a, i) =>
    expect(between(a, corners[(i + 2) % 4]!)).toEqual([0.1, 0.2, 0.3, 0.4]),
  );
});
test('a press makes a small frame, which stays in the picture', () => {
  expect(between([0.5, 0.5], [0.503, 0.499])).toEqual([0.47, 0.47, 0.06, 0.06]);
  expect(between([0, 1], [0, 1])).toEqual([0, 0.94, 0.06, 0.06]);
});
test('whatever is drawn, the server accepts it', () => {
  const some = [0, 0.004, 0.3333333, 0.5, 0.99, 0.996, 1];
  for (const ax of some)
    for (const ay of some)
      for (const bx of some)
        for (const by of some) {
          const [x, y, w, h] = between([ax, ay], [bx, by]);
          expect(Math.min(x, y)).toBeGreaterThanOrEqual(0);
          expect(Math.min(w, h)).toBeGreaterThan(0);
          expect(Math.max(x + w, y + h)).toBeLessThanOrEqual(1 + 1e-9);
        }
});
test('a point outside of the picture is at its edge', () => {
  const box = { left: 100, top: 50, width: 200, height: 100 };
  expect(pointIn(box, 200, 75)).toEqual([0.5, 0.25]);
  expect(pointIn(box, 0, 999)).toEqual([0, 1]);
});
