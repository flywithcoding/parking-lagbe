import { TabShell } from '@/components/nav/TabShell';
import { ownerTabs } from '@/components/nav/tabs';
import { useUnread } from '@/features/notification/api';

/** Five tabs are the most that fit. The dashboard has the button to the notifications, so it shows the dot. */
export default function OwnerTabs() {
  return <TabShell tabs={ownerTabs} unread={useUnread() ? ['dashboard'] : []} />;
}
