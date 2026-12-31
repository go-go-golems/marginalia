// Which component shows an address.
import type { Address } from '../navigation/address.ts';
import { DocumentView } from './DocumentView.tsx';
import { FileView } from './FileView.tsx';
import {
  CommitView,
  NameView,
  OwnView,
  ThreadsView,
  WorkView,
} from './PageViews.tsx';
import { PaperView, StudioView, WorkOfStudio } from './StudioViews.tsx';
import type { ViewProps } from './useView.ts';

export function View({ address: a, active }: ViewProps<Address>) {
  switch (a.kind) {
    case 'doc':
      return <DocumentView address={a} active={active} />;
    case 'file':
      return <FileView address={a} active={active} />;
    case 'name':
      return <NameView address={a} active={active} />;
    case 'commit':
      return <CommitView address={a} active={active} />;
    case 'own':
      return <OwnView address={a} active={active} />;
    case 'studio':
      return <StudioView address={a} active={active} />;
    case 'work':
      return <WorkOfStudio address={a} active={active} />;
    case 'paper':
      return <PaperView address={a} active={active} />;
    case 'plain':
      if (a.page === '/comments' || a.page === '/notes')
        return (
          <ThreadsView
            address={a}
            active={active}
            kind={a.page === '/notes' ? 'notes' : 'comments'}
          />
        );
  }
  return <WorkView address={a} active={active} />;
}
