/**
 * React Query hooks for user management
 * Provides type-safe hooks for fetching, creating, updating, and deleting users
 * Implements optimistic updates for better UX
 */

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { getUsers, createUser, deleteUser, updateUser, UsersApiError } from '../services/usersApi';
import type { NewUserInput, User, UserId } from '../types/user';

/**
 * Query keys for React Query cache management
 * Centralized to ensure consistency across the application
 */
export const usersKeys = {
  all: ['users'] as const,
  lists: () => [...usersKeys.all, 'list'] as const,
  list: (filters?: string) => [...usersKeys.lists(), { filters }] as const,
  details: () => [...usersKeys.all, 'detail'] as const,
  detail: (id: UserId) => [...usersKeys.details(), id] as const,
} as const;

/**
 * Hook to fetch all users with pagination and search
 * 
 * @param params - Query parameters
 * @returns Query result with users data and loading states
 */
export function useUsers(params?: { page?: number; limit?: number; search?: string }) {
  const query = useQuery({
    queryKey: usersKeys.list(params?.search || ''),
    queryFn: () => getUsers(params),
    staleTime: 30_000, // Consider data fresh for 30 seconds
    refetchOnWindowFocus: false,
  });

  return {
    ...query,
    data: query.data as User[] | undefined,
  };
}

/**
 * Hook to create a new user with optimistic updates
 * 
 * @param options - Mutation options
 * @returns Mutation object with mutate function and states
 */
export function useCreateUser(options?: { onSuccess?: () => void }) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (input: NewUserInput) => createUser(input),
    
    // Optimistic update: immediately add user to cache
    onMutate: async (newUser: NewUserInput) => {
      // Cancel any outgoing refetches
      await queryClient.cancelQueries({ queryKey: usersKeys.lists() });

      // Snapshot the previous value for all search variations
      const previousUsers = new Map();
      queryClient.getQueryCache().findAll({ queryKey: usersKeys.lists() }).forEach(query => {
        previousUsers.set(query.queryKey, query.state.data);
      });

      // Optimistically update to the new value
      const tempId = Math.floor(Math.random() * 1_000_000) + 1000;
      const optimisticUser: User = {
        id: tempId,
        name: newUser.name,
        email: newUser.email,
        company: { name: '' },
      };

      // Update all user list queries
      queryClient.getQueryCache().findAll({ queryKey: usersKeys.lists() }).forEach(query => {
        queryClient.setQueryData(query.queryKey, (old: User[] | undefined) => {
          return [optimisticUser, ...(old ?? [])];
        });
      });

      // Return a context object with the snapshotted value
      return { previousUsers, optimisticUser };
    },

    // If the mutation succeeds, keep the optimistic user in cache
    // since JSONPlaceholder doesn't persist data
    onSuccess: () => {
      // Keep the optimistic user as-is since server data won't persist
      // The optimistic update already added the user to cache
      
      // Call success callback if provided
      if (options?.onSuccess) {
        options.onSuccess();
      }
    },

    // If the mutation fails, rollback
    onError: (_error, _variables, context) => {
      if (context?.previousUsers) {
        context.previousUsers.forEach((data, queryKey) => {
          queryClient.setQueryData(queryKey, data);
        });
      }
    },

    // Don't refetch after success to preserve optimistic updates
    // since JSONPlaceholder doesn't persist data
    onSettled: (_data, error) => {
      // Only refetch on error to restore correct state
      if (error) {
        queryClient.invalidateQueries({ queryKey: usersKeys.lists() });
      }
    },
  });
}

/**
 * Hook to delete a user with optimistic updates
 * 
 * @param options - Mutation options
 * @returns Mutation object with mutate function and states
 */
export function useDeleteUser(options?: { onSuccess?: () => void }) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (userId: UserId) => deleteUser(userId),
    
    // Optimistic update: immediately remove user from cache
    onMutate: async (userId: UserId) => {
      // Cancel any outgoing refetches
      await queryClient.cancelQueries({ queryKey: usersKeys.lists() });

      // Snapshot the previous value for all search variations
      const previousUsers = new Map();
      queryClient.getQueryCache().findAll({ queryKey: usersKeys.lists() }).forEach(query => {
        previousUsers.set(query.queryKey, query.state.data);
      });

      // Optimistically update to the new value
      queryClient.getQueryCache().findAll({ queryKey: usersKeys.lists() }).forEach(query => {
        queryClient.setQueryData(query.queryKey, (old: User[] | undefined) => {
          return (old ?? []).filter(user => user.id !== userId);
        });
      });

      // Return a context object with the snapshotted value
      return { previousUsers, deletedUserId: userId };
    },

    // If the mutation fails, rollback
    onError: (_error, _variables, context) => {
      if (context?.previousUsers) {
        context.previousUsers.forEach((data, queryKey) => {
          queryClient.setQueryData(queryKey, data);
        });
      }
    },

    // If the mutation succeeds, call success callback
    onSuccess: () => {
      if (options?.onSuccess) {
        options.onSuccess();
      }
    },

    // Don't refetch after success to preserve optimistic updates
    // since JSONPlaceholder doesn't persist data
    onSettled: (_data, error) => {
      // Only refetch on error to restore correct state
      if (error) {
        queryClient.invalidateQueries({ queryKey: usersKeys.lists() });
      }
    },
  });
}

/**
 * Hook to update a user with optimistic updates
 * 
 * @param options - Mutation options including onSuccess callback
 * @returns Mutation object with mutate function and states
 */
export function useUpdateUser(options?: {
  onSuccess?: () => void;
}) {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: ({ userId, userData }: { userId: UserId; userData: Partial<NewUserInput> }) => 
      updateUser(userId, userData),
    
    // Optimistic update: immediately update user in cache
    onMutate: async ({ userId, userData }) => {
      // Cancel any outgoing refetches
      await queryClient.cancelQueries({ queryKey: usersKeys.lists() });

      // Snapshot the previous values for all user list queries
      const previousQueries = new Map();
      const queries = queryClient.getQueryCache().findAll({ queryKey: usersKeys.lists() });
      
      queries.forEach(query => {
        const data = query.state.data as User[] | undefined;
        if (data) {
          previousQueries.set(query.queryKey, data);
          // Optimistically update each query
          queryClient.setQueryData<User[]>(query.queryKey, (old) => {
            return (old ?? []).map(user => 
              user.id === userId 
                ? { ...user, ...userData }
                : user
            );
          });
        }
      });

      // Return a context object with the snapshotted values
      return { previousQueries, userId, userData };
    },

    // If the mutation fails, rollback
    onError: (_error, _variables, context) => {
      if (context?.previousQueries) {
        context.previousQueries.forEach((data, queryKey) => {
          queryClient.setQueryData(queryKey, data);
        });
      }
    },

    // If the mutation succeeds, call success callback
    onSuccess: () => {
      if (options?.onSuccess) {
        options.onSuccess();
      }
    },

    // Don't refetch after success to preserve optimistic updates
    // since JSONPlaceholder doesn't persist data
    onSettled: (_data, error) => {
      // Only refetch on error to restore correct state
      if (error) {
        queryClient.invalidateQueries({ queryKey: usersKeys.lists() });
      }
    },
  });
}

/**
 * Hook to get a single user by ID
 * 
 * @param userId - ID of the user to fetch
 * @returns Query result with user data and loading states
 */
export function useUser(userId: UserId) {
  return useQuery({
    queryKey: usersKeys.detail(userId),
    queryFn: () => getUsers().then(users => users.find(user => user.id === userId)),
    enabled: !!userId,
    staleTime: 30_000,
  });
}

/**
 * Hook to invalidate all user queries
 * Useful for manual cache invalidation
 * 
 * @returns Function to invalidate queries
 */
export function useInvalidateUsers() {
  const queryClient = useQueryClient();
  
  return () => {
    queryClient.invalidateQueries({ queryKey: usersKeys.lists() });
  };
}

/**
 * Hook to prefetch users data
 * Useful for preloading data before navigation
 * 
 * @returns Function to prefetch users
 */
export function usePrefetchUsers() {
  const queryClient = useQueryClient();
  
  return () => {
    queryClient.prefetchQuery({
      queryKey: usersKeys.list(''),
      queryFn: () => getUsers(),
      staleTime: 30_000,
    });
  };
}

/**
 * Export query keys for external use
 */
export { usersKeys as userQueryKeys };

/**
 * Export error type for error handling
 */
export { UsersApiError };