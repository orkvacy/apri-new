'use client';
import { useSyncExternalStore } from 'react';

const subscribe = () => () => {};

/** False during SSR/hydration, true afterwards; submit buttons stay disabled so an early click cannot do a native form submit. */
export function useHydrated(): boolean {
  return useSyncExternalStore(subscribe, () => true, () => false);
}
