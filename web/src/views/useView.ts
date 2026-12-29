// What all views need: answers only while they are on the screen, and the way to the
// place that the address names.
import { skipToken } from '@reduxjs/toolkit/query';
import { useEffect } from 'react';
import { arrive } from '../navigation/arrive.ts';
import { useSend } from '../state/store.ts';

// A view that another tab covers does not ask for news. RTK Query keeps its last
// answer, and asks again when the view comes back.
export const whileActive = <A>(active: boolean, arg: A) =>
  active ? arg : skipToken;

export function useArrival(key: string, ready: boolean) {
  const send = useSend();
  useEffect(() => {
    if (ready) send(arrive(key));
  }, [key, ready, send]);
}
export interface ViewProps<A> {
  address: A;
  active: boolean; // it is on the screen
}
