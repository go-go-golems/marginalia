// The views of the studio: what each asks the server.
import { useMemo } from 'react';
import { api } from '../api/client.ts';
import type { Address } from '../navigation/address.ts';
import { Go } from '../shell/Html.tsx';
import { useApp } from '../state/store.ts';
import { NowPage, PlanPage, WorksPage } from '../studio/Overview.tsx';
import { src, workURL } from '../studio/shots.ts';
import { WorkPage } from '../studio/WorkPage.tsx';
import { Text } from './DocumentView.tsx';
import { Failed } from './Failed.tsx';
import { Frame } from './Frame.tsx';
import { useArrival, type ViewProps, whileActive } from './useView.ts';

type Of<K> = Extract<Address, { kind: K }>;
const PAGE = { now: NowPage, works: WorksPage, plan: PlanPage };

export function StudioView({
  address: { key, page },
  active,
}: ViewProps<Of<'studio'>>) {
  const { data, error } = api.useStudioQuery(whileActive(active, undefined)),
    Page = PAGE[page];
  useArrival(key, !!data);
  if (error && !data) return <Failed error={error} />;
  return data ? (
    <Frame active={active} version={null}>
      <Page d={data} />
    </Frame>
  ) : null;
}

export function WorkOfStudio({ address, active }: ViewProps<Of<'work'>>) {
  const { data, error } = api.useStudioWorkQuery(
      whileActive(active, address.id),
    ),
    focused = useApp(s => s.dock.focus === address.key);
  useArrival(address.key, !!data);
  if (error && !data) return <Failed error={error} />;
  return data ? (
    <Frame
      title={data.title}
      folder={data.title === data.id ? '' : data.id + ':\u00a0'}
      active={active}
      version={null}
    >
      <WorkPage w={data} focused={active && focused} />
    </Frame>
  ) : null;
}

export function PaperView({ address, active }: ViewProps<Of<'paper'>>) {
  const { id, paper, key } = address,
    { data, error } = api.useStudioPaperQuery(
      whileActive(active, { id, paper }),
    ),
    url = data?.url ?? key,
    on = useMemo(() => ({ url }), [url]);
  useArrival(key, !!data);
  if (error && !data) return <Failed error={error} />;
  if (!data) return null;
  return (
    <Text
      f={data}
      active={active}
      id={url}
      on={on}
      url={url}
      title={data.title}
      folder={data.work + '/'}
      above={
        <p className="eyebrow">
          <Go to={workURL(data.work)}>{data.of}</Go>
        </p>
      }
      end={data.pictures.map(p => (
        <figure key={p.file}>
          <a href={src(p)} target="_blank" rel="noreferrer">
            <img src={src(p)} alt={p.name} loading="lazy" />
          </a>
          <figcaption>
            <code>{p.name}</code> {p.text}
          </figcaption>
        </figure>
      ))}
    />
  );
}
