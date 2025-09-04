/**
 * User type definitions for the User Management application
 * Based on JSONPlaceholder API structure
 */

export interface User {
  readonly id: number;
  name: string;
  email: string;
  company?: {
    name: string;
  };
}

export interface NewUserInput {
  name: string;
  email: string;
}

export interface UserFormData {
  name: string;
  email: string;
}

// API Response types for better type safety
export interface ApiUser {
  id: number;
  name: string;
  email: string;
  username?: string;
  phone?: string;
  website?: string;
  company?: {
    name: string;
    catchPhrase?: string;
    bs?: string;
  };
  address?: {
    street?: string;
    suite?: string;
    city?: string;
    zipcode?: string;
    geo?: {
      lat?: string;
      lng?: string;
    };
  };
}

// Utility types
export type UserId = User['id'];
export type UserEmail = User['email'];
export type UserName = User['name'];

// Form validation types
export interface UserFormErrors {
  name?: string;
  email?: string;
}

// Table props types
export interface UserTableProps {
  users: User[];
  loading: boolean;
  error?: string;
  page: number;
  rowsPerPage: number;
  totalCount: number;
  onPageChange: (page: number) => void;
  onRowsPerPageChange: (rowsPerPage: number) => void;
  onEdit: (user: User) => void;
  onDelete: (user: User) => void;
  searchQuery: string;
}

// State management types
export interface PaginationState {
  page: number;
  rowsPerPage: number;
}

export interface SearchState {
  query: string;
}

export interface DialogState {
  addUser: boolean;
  editUser: boolean;
  confirmDelete: boolean;
  selectedUser: User | null;
}

// API response types
export interface UsersResponse {
  users: User[];
  total: number;
  page: number;
  limit: number;
}

// Dialog props types
export interface AddUserDialogProps {
  open: boolean;
  onClose: () => void;
  onSubmit: (data: UserFormData) => void;
  isLoading?: boolean;
  error?: string;
}

export interface EditUserDialogProps {
  open: boolean;
  onClose: () => void;
  onSubmit: (data: UserFormData) => void;
  user: User | null;
  isLoading?: boolean;
  error?: string;
}

export interface ConfirmDeleteProps {
  open: boolean;
  onClose: () => void;
  onConfirm: (userId: number) => void;
  user: User | null;
  isLoading?: boolean;
  error?: string;
}

// Toolbar props types
export interface UserToolbarProps {
  onSearch: (query: string) => void;
  onAdd: () => void;
  searchValue?: string;
}

// API Error types
export interface ApiError {
  message: string;
  status?: number;
  statusText?: string;
}

// Query keys type
export const USER_QUERY_KEYS = {
  all: ['users'] as const,
  lists: () => [...USER_QUERY_KEYS.all, 'list'] as const,
  list: (filters: string) => [...USER_QUERY_KEYS.lists(), { filters }] as const,
  details: () => [...USER_QUERY_KEYS.all, 'detail'] as const,
  detail: (id: number) => [...USER_QUERY_KEYS.details(), id] as const,
} as const;

export type UserQueryKeys = typeof USER_QUERY_KEYS;