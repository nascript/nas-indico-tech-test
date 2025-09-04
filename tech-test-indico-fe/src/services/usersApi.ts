/**
 * Users API service layer
 * Handles all HTTP requests to the JSONPlaceholder API
 * Provides type-safe API calls with proper error handling
 */

import type { ApiUser, User, NewUserInput, ApiError } from '../types/user';

/**
 * Base URL for the JSONPlaceholder API
 */
const BASE_URL = 'https://jsonplaceholder.typicode.com/users' as const;

/**
 * Custom error class for API errors
 */
class UsersApiError extends Error implements ApiError {
  public readonly status?: number;
  public readonly statusText?: string;

  constructor(message: string, status?: number, statusText?: string) {
    super(message);
    this.name = 'UsersApiError';
    this.status = status;
    this.statusText = statusText;
  }
}

/**
 * Generic fetch wrapper with error handling
 */
async function apiRequest<T>(
  url: string,
  options?: RequestInit
): Promise<T> {
  try {
    const response = await fetch(url, {
      headers: {
        'Content-Type': 'application/json',
        ...options?.headers,
      },
      ...options,
    });

    if (!response.ok) {
      throw new UsersApiError(
        `HTTP Error: ${response.status} ${response.statusText}`,
        response.status,
        response.statusText
      );
    }

    // Handle empty responses (like DELETE)
    const contentType = response.headers.get('content-type');
    if (!contentType?.includes('application/json')) {
      return {} as T;
    }

    const data = await response.json();
    return data as T;
  } catch (error) {
    if (error instanceof UsersApiError) {
      throw error;
    }
    
    // Handle network errors
    throw new UsersApiError(
      error instanceof Error ? error.message : 'Network error occurred'
    );
  }
}

/**
 * Transform API user to application user format
 */
function transformApiUser(apiUser: ApiUser): User {
  return {
    id: apiUser.id,
    name: apiUser.name,
    email: apiUser.email,
    company: apiUser.company ? {
      name: apiUser.company.name,
    } : undefined,
  };
}

/**
 * Fetch all users from the API with optional search filtering
 * 
 * @param params - Query parameters including search
 * @returns Promise resolving to array of users
 * @throws UsersApiError when request fails
 */
export async function getUsers(params?: { page?: number; limit?: number; search?: string }): Promise<User[]> {
  try {
    const apiUsers = await apiRequest<ApiUser[]>(BASE_URL);
    let users = apiUsers.map(transformApiUser);
    
    // Fallback client-side search filtering if server doesn't support it
    if (params?.search && params.search.trim() && users.length > 0) {
      const searchTerm = params.search.toLowerCase().trim();
      users = users.filter(user => 
        user.name.toLowerCase().includes(searchTerm) ||
        user.email.toLowerCase().includes(searchTerm) ||
        (user.company?.name && user.company.name.toLowerCase().includes(searchTerm))
      );
    }
    
    return users;
  } catch (error) {
    throw new UsersApiError(
      error instanceof Error ? error.message : 'Failed to fetch users'
    );
  }
}

/**
 * Create a new user
 * Note: This is a dummy operation as JSONPlaceholder doesn't persist data
 * 
 * @param userData - User data to create
 * @returns Promise resolving to created user data
 * @throws UsersApiError when request fails
 */
export async function createUser(userData: NewUserInput): Promise<Partial<User>> {
  try {
    const response = await apiRequest<ApiUser>(BASE_URL, {
      method: 'POST',
      body: JSON.stringify(userData),
    });

    return {
      id: response.id,
      name: userData.name,
      email: userData.email,
      company: { name: '' }, // Default empty company for new users
    };
  } catch (error) {
    throw new UsersApiError(
      error instanceof Error ? error.message : 'Failed to create user'
    );
  }
}

/**
 * Delete a user by ID
 * Note: This is a dummy operation as JSONPlaceholder doesn't persist data
 * 
 * @param userId - ID of user to delete
 * @returns Promise resolving to success status
 * @throws UsersApiError when request fails
 */
export async function deleteUser(userId: number): Promise<boolean> {
  try {
    await apiRequest(`${BASE_URL}/${userId}`, {
      method: 'DELETE',
    });
    return true;
  } catch (error) {
    throw new UsersApiError(
      error instanceof Error ? error.message : 'Failed to delete user'
    );
  }
}

/**
 * Update a user by ID
 * Note: This is a dummy operation as JSONPlaceholder doesn't persist data
 * 
 * @param userId - ID of user to update
 * @param userData - Updated user data
 * @returns Promise resolving to updated user data
 * @throws UsersApiError when request fails
 */
export async function updateUser(
  userId: number,
  userData: Partial<NewUserInput>
): Promise<Partial<User>> {
  try {
    const response = await apiRequest<ApiUser>(`${BASE_URL}/${userId}`, {
      method: 'PUT',
      body: JSON.stringify(userData),
    });

    return transformApiUser(response);
  } catch (error) {
    throw new UsersApiError(
      error instanceof Error ? error.message : 'Failed to update user'
    );
  }
}

/**
 * Get a single user by ID
 * 
 * @param userId - ID of user to fetch
 * @returns Promise resolving to user data
 * @throws UsersApiError when request fails
 */
export async function getUser(userId: number): Promise<User> {
  try {
    const apiUser = await apiRequest<ApiUser>(`${BASE_URL}/${userId}`);
    return transformApiUser(apiUser);
  } catch (error) {
    throw new UsersApiError(
      error instanceof Error ? error.message : 'Failed to fetch user'
    );
  }
}

/**
 * Export the custom error class for use in other modules
 */
export { UsersApiError };

/**
 * Export types for external use
 */
export type { ApiError };