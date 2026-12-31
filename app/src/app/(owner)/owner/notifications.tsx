import { NotificationsScreen } from '@/features/notification/NotificationsScreen';

export default function OwnerNotifications() {
  return <NotificationsScreen bookings="/owner/bookings" back="/owner" />;
}
