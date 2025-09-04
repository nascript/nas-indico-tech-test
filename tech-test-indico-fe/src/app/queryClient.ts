/**
 * React Query client configuration
 * Configured with optimal defaults for the User Management application
 */

import { QueryClient } from '@tanstack/react-query';

/**
 * Create and configure the React Query client
 * with optimized settings for better performance and UX
 */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      // Cache data for 30 seconds to reduce unnecessary API calls
      staleTime: 30_000,
      // Don't refetch on window focus to avoid interrupting user workflow
      refetchOnWindowFocus: false,
      // Retry failed requests up to 3 times
      retry: 3,
      // Use exponential backoff for retries
      retryDelay: (attemptIndex) => Math.min(1000 * 2 ** attemptIndex, 30000),
      // Keep data in cache for 5 minutes after component unmount
      gcTime: 5 * 60 * 1000,
    },
    mutations: {
      // Retry failed mutations once
      retry: 1,
      // Use shorter retry delay for mutations
      retryDelay: 1000,
    },
  },
});

/**
 * Type-safe query client instance
 * Export for use in components and hooks
 */
export type QueryClientType = typeof queryClient;

/**
 * Default export for convenience
 */
export default queryClient;