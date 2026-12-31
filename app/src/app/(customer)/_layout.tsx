import { Stack } from 'expo-router';

import { CustomerGuard } from '@/components/nav/Guard';
import { stackOptions } from '@/lib/web';

export default function CustomerLayout() {
  return (
    <CustomerGuard>
      <Stack screenOptions={stackOptions} />
    </CustomerGuard>
  );
}
