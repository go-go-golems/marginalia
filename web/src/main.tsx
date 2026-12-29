// The page begins here.
import { createRoot } from 'react-dom/client';
import { Provider } from 'react-redux';
import { App } from './App.tsx';
import { keepUp } from './live/live.ts';
import { followFocus } from './navigation/open.ts';
import { showOthers } from './people/flags.ts';
import { tellOthers } from './people/tell.ts';
import { makeStore } from './state/store.ts';
import './style/colors.css';
import './style/style.css';
import { drawDiagrams } from './text/diagram.ts';

const store = makeStore();
drawDiagrams();
followFocus(store);
keepUp(store);
showOthers(store);
tellOthers(store);
createRoot(document.getElementById('root')!).render(
  <Provider store={store}>
    <App />
  </Provider>,
);
