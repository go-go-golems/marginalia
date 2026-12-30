// A PNG from nothing: of one colour, with a rectangle in another.
import { crc32, deflateSync } from 'node:zlib';

type Colour = [red: number, green: number, blue: number];
export function png(
  [w, h]: [number, number],
  ground: Colour,
  box: [x: number, y: number, w: number, h: number] = [0, 0, 0, 0],
  colour: Colour = [255, 255, 255],
) {
  const part = (name: string, data: Buffer) => {
      const out = Buffer.alloc(12 + data.length);
      out.writeUInt32BE(data.length);
      out.write(name, 4, 'latin1');
      data.copy(out, 8);
      out.writeUInt32BE(crc32(out.subarray(4, -4)), out.length - 4);
      return out;
    },
    head = Buffer.alloc(13),
    rows = Buffer.alloc(h * (1 + 3 * w)); // each row begins with 0: no filter
  head.writeUInt32BE(w);
  head.writeUInt32BE(h, 4);
  head.set([8, 2, 0, 0, 0], 8); // 8 bits for each of three colours
  for (let y = 0; y < h; y++)
    for (let x = 0; x < w; x++) {
      const [a, b, c, d] = box,
        inside = x >= a && x < a + c && y >= b && y < b + d;
      rows.set(inside ? colour : ground, y * (1 + 3 * w) + 1 + 3 * x);
    }
  return Buffer.concat([
    Buffer.from('\x89PNG\r\n\x1a\n', 'latin1'),
    part('IHDR', head),
    part('IDAT', deflateSync(rows)),
    part('IEND', Buffer.alloc(0)),
  ]);
}
