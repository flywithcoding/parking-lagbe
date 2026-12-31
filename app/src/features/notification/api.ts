import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { api } from '@/lib/api';
import { useSession } from '@/lib/session';

export type Notification = {
  id: string;
  /** What happened, such as booking_confirmed. Those for the owner of a garage start with owner_. */
  type: string;
  title: string;
  message: string;
  booking_id: string | null;
  is_read: boolean;
  created_at: string;
};
type Part = { notifications: Notification[]; more: boolean };

function useKey() {
  const session = useSession();
  return ['notifications', session.status === 'user' ? session.id : undefined];
}

export function useNotifications() {
  const key = useKey();
  return useInfiniteQuery({
    queryKey: [...key, 'list'],
    enabled: !!key[1],
    initialPageParam: '',
    queryFn: ({ pageParam, signal }) => api<Part>(`/v1/notifications?${new URLSearchParams({ after: pageParam })}`, { signal }),
    getNextPageParam: (last) => (last.more ? last.notifications.at(-1)?.id : undefined),
  });
}

/** How many are unread. The push says at once that there is a new one. Asking each minute is for when the push is lost. */
export function useUnread() {
  const key = useKey();
  const { data } = useQuery({
    queryKey: [...key, 'unread'],
    enabled: !!key[1],
    refetchInterval: 60_000,
    queryFn: ({ signal }) => api<{ unread: number }>('/v1/notifications/unread', { signal }),
  });
  return data?.unread ?? 0;
}

/** Marks one as read, or with `upTo` that one and every older one. */
export function useRead() {
  const cache = useQueryClient();
  return useMutation({
    mutationFn: ({ id, upTo }: { id: string; upTo?: boolean }) =>
      upTo ? api<void>('/v1/notifications/read', { method: 'POST', body: { last: id } }) : api<void>(`/v1/notifications/${id}/read`, { method: 'POST' }),
    onSuccess: () => cache.invalidateQueries({ queryKey: ['notifications'] }),
  });
}
