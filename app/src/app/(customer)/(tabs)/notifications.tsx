import { SignedInOnly } from '@/components/nav/SignedInOnly';
import { NotificationsScreen } from '@/features/notification/NotificationsScreen';

export default function CustomerNotifications() {
  return (
    <SignedInOnly title="Notifications" icon="bell" text="Sign in to see news about your bookings.">
      <NotificationsScreen bookings="/bookings" />
    </SignedInOnly>
  );
}
