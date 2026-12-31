// The views that are pages: what each asks the server, and the page that shows it.
import type { ReactNode } from 'react';
import { api } from '../api/client.ts';
import type { Address } from '../navigation/address.ts';
import { CommitPage } from '../pages/CommitPage.tsx';
import { NamePage } from '../pages/NamePage.tsx';
import { OwnPage } from '../pages/own.tsx';
import { ThreadsPage } from '../pages/ThreadsPage.tsx';
import { FolderPage } from '../pages/lists.tsx';
import {
  Commits,
  Diary,
  Home,
  Texts,
  TicketPage,
  Tickets,
} from '../pages/work.tsx';
import { useApp } from '../state/store.ts';
import { Failed } from './Failed.tsx';
import { Frame } from './Frame.tsx';
import { useArrival, type ViewProps, whileActive } from './useView.ts';

function Answer<T>({
  view: { address, active },
  answer: { data, error },
  children,
}: {
  view: ViewProps<Address>;
  answer: { data?: T; error?: unknown };
  children: (data: NonNullable<T>) => ReactNode;
}) {
  useArrival(address.key, data !== undefined);
  if (error && data === undefined) return <Failed error={error} />;
  if (data == null) return null;
  return (
    <Frame active={active} version={null}>
      {children(data)}
    </Frame>
  );
}

export function WorkView(props: ViewProps<Address>) {
  const { address: a, active } = props,
    work = api.useWorkQuery(whileActive(active, undefined));
  return (
    <Answer view={props} answer={work}>
      {d => {
        switch (a.kind) {
          case 'list':
            return <Texts d={d} name={a.name} />;
          case 'folder':
            return <FolderPage d={d} to={a.to} />;
          case 'ticket':
            return <TicketPage d={d} id={a.id} />;
          case 'plain':
            return a.page === '/tickets' ? (
              <Tickets d={d} />
            ) : a.page === '/diary' ? (
              <Diary d={d} />
            ) : (
              <Commits d={d} />
            );
          default:
            return <Home d={d} />;
        }
      }}
    </Answer>
  );
}
export function OwnView(props: ViewProps<Address>) {
  const { key } = props.address,
    set = useApp(s => s.params[key] ?? ''),
    answer = api.usePageQuery(whileActive(props.active, { address: key, set })),
    { data, currentData, isFetching, error } = answer;
  return (
    <Answer view={props} answer={answer}>
      {p => (
        <OwnPage
          page={key}
          p={p}
          answered={!!data && currentData === data}
          error={isFetching ? undefined : error}
        />
      )}
    </Answer>
  );
}
export function CommitView(props: ViewProps<Extract<Address, { id: string }>>) {
  const { address, active } = props;
  return (
    <Answer
      view={props}
      answer={api.useCommitQuery(whileActive(active, address.id))}
    >
      {c => <CommitPage c={c} />}
    </Answer>
  );
}
export function NameView(props: ViewProps<Extract<Address, { kind: 'name' }>>) {
  const {
    address: { id, at },
    active,
  } = props;
  return (
    <Answer
      view={props}
      answer={api.useNameQuery(whileActive(active, { id, at }))}
    >
      {n => <NamePage n={n} />}
    </Answer>
  );
}
export function ThreadsView(
  props: ViewProps<Address> & { kind: 'comments' | 'notes' },
) {
  return (
    <Answer
      view={props}
      answer={api.useThreadsQuery(whileActive(props.active, undefined))}
    >
      {all => <ThreadsPage all={all} kind={props.kind} />}
    </Answer>
  );
}
