// A picture of the repository, with the comments on it.
import type { ReactNode } from 'react';
import type { FileAnswer } from '../api/types.ts';
import { lastPart } from '../navigation/address.ts';
import { Stage } from '../picture/Stage.tsx';
import { Frame, type Side } from './Frame.tsx';

export const isPicture = (path: string) =>
  /\.(png|jpe?g|gif|webp|svg)$/i.test(path);

const enc = (p: string) => p.split('/').map(encodeURIComponent).join('/');

export function PictureFile({
  f,
  active,
  tools,
  side,
}: {
  f: FileAnswer;
  active: boolean;
  tools: ReactNode;
  side: Side | null;
}) {
  const name = lastPart(f.path),
    // the stamp: a picture that has changed is loaded again
    asked = new URLSearchParams({ ...(f.at && { at: f.at }), v: f.stamp });
  return (
    <Frame
      title={name}
      folder={f.path.slice(0, -name.length)}
      active={active}
      version={f.stamp}
      tools={tools}
      side={side}
    >
      <div className="page wide">
        <Stage
          shot={{ src: `/picture/${enc(f.path)}?${asked}`, alt: name }}
          threads={f.threads}
          on={{ path: f.path, at: f.at }}
        />
      </div>
    </Frame>
  );
}
