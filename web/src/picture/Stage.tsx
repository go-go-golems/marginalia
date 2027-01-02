// A picture that one can comment on: a frame that is drawn on it says where. The
// comments with a frame are shown on it, and all of them below.
import { type CSSProperties, type ReactNode, useState } from 'react';
import type { Area, Thread } from '../api/types.ts';
import { beginOn, bookmark } from '../comments/actions.ts';
import { NewThread, useAside } from '../comments/Composer.tsx';
import { ThreadView } from '../comments/ThreadView.tsx';
import { reach, viewAround } from '../navigation/arrive.ts';
import { copy, showMenu } from '../shell/overlay.ts';
import type { Thing } from '../state/drafts.ts';
import { useApp, useSend } from '../state/store.ts';
import { between, placeOf, type Point, pointIn } from './area.ts';

export interface Shot {
  src: string;
  alt: string;
  w?: number; // pixels, if they are known before it is loaded
  h?: number;
}
const NONE: Thread[] = [];

export function Stage({
  shot,
  before,
  threads,
  others = NONE,
  on,
  children,
}: {
  shot: Shot;
  before?: Shot | null; // to compare with: it lies on the left part
  threads: Thread[];
  others?: Thread[]; // of other pictures of the same place
  on: Thing; // what a new comment is about
  children?: ReactNode; // between the picture and its comments
}) {
  const send = useSend(),
    key = 'picture:' + (on.url ?? `${on.path}@${on.at ?? ''}`),
    draft = useApp(s => s.drafts[key]),
    begun = draft && 'on' in draft ? draft.on : null,
    later = useAside(key).flatMap(d => ('on' in d ? [{ d, on: d.on }] : [])),
    [loaded, setLoaded] = useState<{ src: string; w: number; h: number }>(),
    [large, setLarge] = useState(false),
    [share, setShare] = useState(50),
    size = loaded?.src === shot.src ? loaded : shot,
    framed = threads.filter(t => t.area && !t.resolved),
    // those that are not sent yet go on with the numbers
    spots = later.filter(x => x.on?.area),
    numberOf = (x: (typeof later)[number]) =>
      framed.length + spots.indexOf(x) + 1,
    write = (area?: Area, note = false) =>
      send(beginOn(key, { ...on, area }, note)),
    draw = useDrawing(area => write(area, draft?.kind === 'note'));

  const go = (t: Thread) => (e: React.MouseEvent) =>
    send(reach(viewAround(e.currentTarget)!.dataset.key!, '#t-' + t.id));
  const menu = (e: React.MouseEvent<HTMLElement>) => {
    if (e.shiftKey) return; // the browser's own
    e.preventDefault();
    const at = pointIn(
        e.currentTarget.getBoundingClientRect(),
        e.clientX,
        e.clientY,
      ),
      area = between(at, at),
      address = on.url ?? '/src/' + on.path + (on.at ? '?at=' + on.at : '');
    showMenu({
      by: { x: e.clientX, y: e.clientY },
      items: [
        { text: 'Comment on this spot', act: () => write(area) },
        { text: 'Note to myself', act: () => write(area, true) },
        { text: 'Bookmark', act: () => send(bookmark(on)) },
        {
          text: 'Copy a link to this picture',
          act: () => void copy(location.origin + address),
        },
      ],
    });
  };
  return (
    <>
      <div className={'around' + (large ? ' large' : '')}>
        <div
          className="stage"
          style={
            {
              '--w': size.w ?? 1200,
              '--h': size.h ?? 800,
            } as CSSProperties
          }
          onContextMenu={menu}
          {...draw.handlers}
        >
          <img
            src={shot.src}
            alt={shot.alt}
            draggable={false}
            onLoad={e => {
              const { naturalWidth: w, naturalHeight: h } = e.currentTarget;
              if (w && h) setLoaded({ src: shot.src, w, h });
            }}
          />
          {before && (
            <>
              <img
                className="before"
                src={before.src}
                alt={before.alt}
                draggable={false}
                style={{ clipPath: `inset(0 ${100 - share}% 0 0)` }}
              />
              <i className="edge" style={{ left: share + '%' }} />
            </>
          )}
          {others.map(
            t =>
              t.area && (
                <button
                  type="button"
                  key={t.id}
                  className="mark other"
                  style={placeOf(t.area)}
                  title={`${t.title}: ${t.messages[0]!.text}`}
                  onClick={go(t)}
                />
              ),
          )}
          {framed.map((t, i) => (
            <button
              type="button"
              key={t.id}
              className={
                'mark' +
                (t.exact === false ? ' other' : '') +
                (t.area![1] < 0.05 ? ' top' : '')
              }
              style={placeOf(t.area!)}
              title={t.messages[0]!.text}
              onClick={go(t)}
            >
              <b>{i + 1}</b>
            </button>
          ))}
          {later.map(
            x =>
              x.on?.area && (
                <i
                  key={x.d.key}
                  className={'mark fresh' + (x.on.area[1] < 0.05 ? ' top' : '')}
                  style={placeOf(x.on.area)}
                >
                  <b>{numberOf(x)}</b>
                </i>
              ),
          )}
          {(draw.area ?? begun?.area) && (
            <i
              className="mark fresh"
              style={placeOf((draw.area ?? begun?.area)!)}
            />
          )}
        </div>
      </div>
      <div className="below">
        {children}
        {before && (
          <label className="share">
            {before.alt}
            <input
              type="range"
              aria-label="How much of each picture is shown"
              value={share}
              onChange={e => setShare(+e.target.value)}
            />
            {shot.alt}
          </label>
        )}
        <span className="sp" />
        <span className="dim">Draw a frame to comment</span>
        <button type="button" className="btn" onClick={() => write()}>
          Comment on all of it
        </button>
        <button
          type="button"
          className="btn tog"
          aria-pressed={large}
          onClick={() => setLarge(!large)}
        >
          Full size
        </button>
      </div>
      <div className="list">
        {draft && (
          <NewThread
            draftKey={key}
            on={begun}
            name={
              draft.kind === 'note'
                ? 'Save note'
                : begun?.area
                  ? 'Comment on this spot'
                  : 'Comment'
            }
          />
        )}
        {later.map(x => (
          <div key={x.d.key} className="numbered">
            {x.on?.area && <b>{numberOf(x)}</b>}
            <NewThread
              draftKey={x.d.key}
              on={x.on}
              name={x.on?.area ? 'Comment on this spot' : 'Comment'}
            />
          </div>
        ))}
        {threads.map(t => (
          <div key={t.id} className="numbered">
            {framed.includes(t) && <b>{framed.indexOf(t) + 1}</b>}
            <ThreadView t={t} />
          </div>
        ))}
      </div>
    </>
  );
}

// A frame is drawn with the mouse, or a press makes one. A finger scrolls the page,
// so it can only press.
function useDrawing(done: (area: Area) => void) {
  const [from, setFrom] = useState<Point | null>(null),
    [area, setArea] = useState<Area | null>(null);
  const at = (e: React.PointerEvent<HTMLElement>) =>
    pointIn(e.currentTarget.getBoundingClientRect(), e.clientX, e.clientY);
  const stop = () => {
    setFrom(null);
    setArea(null);
  };
  return {
    area,
    handlers: {
      onPointerDown: (e: React.PointerEvent<HTMLElement>) => {
        if (e.button || (e.target as Element).closest('.mark')) return;
        e.currentTarget.setPointerCapture(e.pointerId);
        setFrom(at(e));
      },
      onPointerMove: (e: React.PointerEvent<HTMLElement>) => {
        if (from) setArea(between(from, at(e)));
      },
      onPointerUp: (e: React.PointerEvent<HTMLElement>) => {
        if (from) done(between(from, at(e)));
        stop();
      },
      onPointerCancel: stop,
    },
  };
}
