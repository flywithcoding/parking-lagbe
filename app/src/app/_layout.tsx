import { QueryClientProvider } from '@tanstack/react-query';
import { Stack } from 'expo-router';
import { useEffect, useState } from 'react';
import { StyleSheet, View } from 'react-native';

import { Toaster } from '@/components/browser/Toaster';
import { OfflineBar } from '@/components/ui/OfflineBar';
import { newQueryClient } from '@/lib/queryClient';
import { useSession } from '@/lib/session';
import { useLive } from '@/lib/useLive';
import { stackOptions } from '@/lib/web';
import { colors } from '@/theme';

export default function RootLayout() {
  // One for each page load. On the server, a shared one would mix people's data.
  const [queryClient] = useState(newQueryClient);
  const session = useSession();
  const user = session.status === 'user' ? session.id : undefined;
  // Nothing that one person loaded stays for the next one on the same phone.
  useEffect(() => (user ? () => queryClient.clear() : undefined), [user, queryClient]);
  return (
    <QueryClientProvider client={queryClient}>
      {user && <Live userId={user} />}
      <View style={styles.app}>
        <OfflineBar />
        <Stack screenOptions={stackOptions} />
      </View>
      <Toaster />
    </QueryClientProvider>
  );
}

/** One connection for every page. */
function Live({ userId }: { userId: string }) {
  useLive(userId);
  return null;
}

const styles = StyleSheet.create({
  app: { flex: 1, backgroundColor: colors.background },
});
