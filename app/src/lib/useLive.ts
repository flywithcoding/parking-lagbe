import { useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';

import { supabase } from './supabase';

// Supabase hands out the old channel for as long as it is still closing, so a new one waits for that.
let closing: Promise<unknown> = Promise.resolve();

/** Use it once, for the whole website. The push only says "something changed"; the API stays the source of truth. */
export function useLive(userId: string) {
  const queryClient = useQueryClient();
  useEffect(() => {
    let active = true;
    let channel: ReturnType<typeof supabase.channel> | undefined;
    const refresh = (...keys: string[]) => keys.forEach((key) => void queryClient.invalidateQueries({ queryKey: [key] }));
    async function listen() {
      await closing;
      await supabase.realtime.setAuth();
      if (!active) return;
      let joined = false;
      channel = supabase
        .channel(`user:${userId}`, { config: { private: true } })
        .on('broadcast', { event: 'booking_changed' }, () => refresh('bookings'))
        // Every message is about a booking, and for owners it is the only sign that one has changed.
        .on('broadcast', { event: 'notification' }, () => refresh('notifications', 'bookings'))
        .subscribe((status) => {
          if (status !== 'SUBSCRIBED') return;
          if (joined) refresh('notifications', 'bookings'); // back after a lost connection, which may have hidden a change
          joined = true;
        });
    }
    listen().catch(() => {}); // without the push, the pages still refresh when they are opened
    return () => {
      active = false;
      if (channel) closing = supabase.removeChannel(channel).catch(() => {});
    };
  }, [userId, queryClient]);
}
