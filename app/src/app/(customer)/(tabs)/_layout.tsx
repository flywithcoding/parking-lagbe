import { TabShell } from '@/components/nav/TabShell';
import { customerTabs } from '@/components/nav/tabs';
import { useUnread } from '@/features/notification/api';

export default function CustomerTabs() {
  return <TabShell tabs={customerTabs} unread={useUnread() ? ['notifications'] : []} />;
}
