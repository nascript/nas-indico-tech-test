/**
 * Users Page Component
 * Main page that integrates all user management functionality
 * Manages state for search, pagination, and dialog visibility
 */

import React, { useState, useCallback, useMemo, useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import {
  Container,
  Box,
  Alert,
  Snackbar,
  CircularProgress,
  Backdrop,
} from '@mui/material';
import UserToolbar from '../components/users/UserToolbar';
import UserTable from '../components/users/UserTable';
import AddUserDialog from '../components/users/AddUserDialog';
import EditUserDialog from '../components/users/EditUserDialog';
import ConfirmDelete from '../components/users/ConfirmDelete';
import {
  useUsers,
  useCreateUser,
  useUpdateUser,
  useDeleteUser,
} from '../hooks/useUsers';
import type {
  User,
  UserFormData,
  PaginationState,
  SearchState,
  DialogState,
} from '../types/user';

/**
 * Default pagination settings
 */
const DEFAULT_PAGINATION: PaginationState = {
  page: 0,
  rowsPerPage: 10,
};

/**
 * Default search settings
 */
const DEFAULT_SEARCH: SearchState = {
  query: '',
};

/**
 * Default dialog state
 */
const DEFAULT_DIALOG: DialogState = {
  addUser: false,
  editUser: false,
  confirmDelete: false,
  selectedUser: null,
};

/**
 * Success message types
 */
type SuccessMessage = {
  open: boolean;
  message: string;
};

/**
 * UsersPage component - Main user management page
 * 
 * @returns JSX element
 */
export default function UsersPage(): React.JSX.Element {
  // URL search params for filter management
  const [searchParams, setSearchParams] = useSearchParams();
  
  // State management
  const [pagination, setPagination] = useState<PaginationState>(DEFAULT_PAGINATION);
  const [dialogs, setDialogs] = useState<DialogState>(DEFAULT_DIALOG);
  
  // Get search query from URL parameters
  const searchQuery = searchParams.get('name') || '';
  const [successMessage, setSuccessMessage] = useState<SuccessMessage>({
    open: false,
    message: '',
  });

  // React Query hooks
  const {
    data: usersData,
    isLoading: isLoadingUsers,
    error: usersError,
    refetch: refetchUsers,
  } = useUsers({
    page: pagination.page + 1, // API uses 1-based indexing
    limit: pagination.rowsPerPage,
    search: searchQuery,
  });

  const {
    mutate: createUser,
    isPending: isCreatingUser,
    error: createUserError,
  } = useCreateUser({
    onSuccess: () => {
      setDialogs((prev: DialogState) => ({ ...prev, addUser: false }));
      setSuccessMessage({
        open: true,
        message: 'User created successfully!',
      });
      refetchUsers();
    },
  });

  const {
    mutate: updateUser,
    isPending: isUpdatingUser,
    error: updateUserError,
  } = useUpdateUser({
    onSuccess: () => {
      setDialogs((prev: DialogState) => ({ ...prev, editUser: false, selectedUser: null }));
      setSuccessMessage({
        open: true,
        message: 'User updated successfully!',
      });
      refetchUsers();
    },
  });

  const {
    mutate: deleteUser,
    isPending: isDeletingUser,
    error: deleteUserError,
  } = useDeleteUser({
    onSuccess: () => {
      setDialogs((prev: DialogState) => ({ ...prev, confirmDelete: false, selectedUser: null }));
      setSuccessMessage({
        open: true,
        message: 'User deleted successfully!',
      });
      refetchUsers();
    },
  });

  // Memoized computed values
  const users = useMemo(() => usersData || [], [usersData]);
  const totalCount = useMemo(() => usersData?.length || 0, [usersData]);
  const hasError = useMemo(() => 
    usersError || createUserError || updateUserError || deleteUserError, 
    [usersError, createUserError, updateUserError, deleteUserError]
  );

  /**
   * Handle search query change
   */
  const handleSearch = useCallback((query: string) => {
    const newSearchParams = new URLSearchParams(searchParams);
    if (query.trim()) {
      newSearchParams.set('name', query.trim());
    } else {
      newSearchParams.delete('name');
    }
    setSearchParams(newSearchParams);
    setPagination((prev: PaginationState) => ({ ...prev, page: 0 })); // Reset to first page
  }, [searchParams, setSearchParams]);

  /**
   * Handle page change
   */
  const handlePageChange = useCallback((newPage: number) => {
    setPagination((prev: PaginationState) => ({ ...prev, page: newPage }));
  }, []);

  /**
   * Handle rows per page change
   */
  const handleRowsPerPageChange = useCallback((newRowsPerPage: number) => {
    setPagination({
      page: 0,
      rowsPerPage: newRowsPerPage,
    });
  }, []);

  /**
   * Handle add user dialog open
   */
  const handleAddUserOpen = useCallback(() => {
    setDialogs((prev: DialogState) => ({ ...prev, addUser: true }));
  }, []);

  /**
   * Handle add user dialog close
   */
  const handleAddUserClose = useCallback(() => {
    setDialogs((prev: DialogState) => ({ ...prev, addUser: false }));
  }, []);

  /**
   * Handle add user form submit
   */
  const handleAddUserSubmit = useCallback((userData: UserFormData) => {
    createUser({
      name: userData.name.trim(),
      email: userData.email.trim().toLowerCase(),
    });
  }, [createUser]);

  /**
   * Handle edit user dialog open
   */
  const handleEditUserOpen = useCallback((user: User) => {
    setDialogs((prev: DialogState) => ({
      ...prev,
      editUser: true,
      selectedUser: user,
    }));
  }, []);

  /**
   * Handle edit user dialog close
   */
  const handleEditUserClose = useCallback(() => {
    setDialogs((prev: DialogState) => ({
      ...prev,
      editUser: false,
      selectedUser: null,
    }));
  }, []);

  /**
   * Handle edit user form submit
   */
  const handleEditUserSubmit = useCallback((userData: UserFormData) => {
    if (dialogs.selectedUser) {
      updateUser({
        userId: dialogs.selectedUser.id,
        userData: {
          name: userData.name.trim(),
          email: userData.email.trim().toLowerCase(),
        },
      });
    }
  }, [updateUser, dialogs.selectedUser]);

  /**
   * Handle delete user dialog open
   */
  const handleDeleteUserOpen = useCallback((user: User) => {
    setDialogs((prev: DialogState) => ({
      ...prev,
      confirmDelete: true,
      selectedUser: user,
    }));
  }, []);

  /**
   * Handle delete user dialog close
   */
  const handleDeleteUserClose = useCallback(() => {
    setDialogs((prev: DialogState) => ({
      ...prev,
      confirmDelete: false,
      selectedUser: null,
    }));
  }, []);

  /**
   * Handle delete user confirmation
   */
  const handleDeleteUserConfirm = useCallback((userId: number) => {
    deleteUser(userId);
  }, [deleteUser]);

  /**
   * Handle success message close
   */
  const handleSuccessMessageClose = useCallback(() => {
    setSuccessMessage((prev: SuccessMessage) => ({ ...prev, open: false }));
  }, []);

  /**
   * Format error message for display
   */
  const getErrorMessage = useCallback((error: unknown): string => {
    if (error instanceof Error) {
      return error.message;
    }
    return 'An unexpected error occurred. Please try again.';
  }, []);

  return (
    <Container maxWidth="lg" sx={{ py: 4 }}>
      <Box sx={{ minHeight: '100vh' }}>
        {/* Page Header and Toolbar */}
        <UserToolbar
          onSearch={handleSearch}
          onAdd={handleAddUserOpen}
          searchValue={searchQuery}
        />

        {/* Main Content */}
        <Box sx={{ mt: 3 }}>
          {/* Global Error Alert */}
          {hasError && (
            <Alert 
              severity="error" 
              sx={{ mb: 3 }}
              onClose={() => window.location.reload()}
            >
              {getErrorMessage(hasError)}
            </Alert>
          )}

          {/* Users Table */}
          <UserTable
            users={users}
            loading={isLoadingUsers}
            error={usersError ? getErrorMessage(usersError) : undefined}
            page={pagination.page}
            rowsPerPage={pagination.rowsPerPage}
            totalCount={totalCount}
            onPageChange={handlePageChange}
            onRowsPerPageChange={handleRowsPerPageChange}
            onEdit={handleEditUserOpen}
            onDelete={handleDeleteUserOpen}
            searchQuery={searchQuery}
          />
        </Box>

        {/* Add User Dialog */}
        <AddUserDialog
          open={dialogs.addUser}
          onClose={handleAddUserClose}
          onSubmit={handleAddUserSubmit}
          isLoading={isCreatingUser}
          error={createUserError ? getErrorMessage(createUserError) : undefined}
        />

        {/* Edit User Dialog */}
        <EditUserDialog
          open={dialogs.editUser}
          onClose={handleEditUserClose}
          onSubmit={handleEditUserSubmit}
          user={dialogs.selectedUser}
          isLoading={isUpdatingUser}
          error={updateUserError ? getErrorMessage(updateUserError) : undefined}
        />

        {/* Confirm Delete Dialog */}
        <ConfirmDelete
          open={dialogs.confirmDelete}
          onClose={handleDeleteUserClose}
          onConfirm={handleDeleteUserConfirm}
          user={dialogs.selectedUser}
          isLoading={isDeletingUser}
          error={deleteUserError ? getErrorMessage(deleteUserError) : undefined}
        />

        {/* Success Message Snackbar */}
        <Snackbar
          open={successMessage.open}
          autoHideDuration={4000}
          onClose={handleSuccessMessageClose}
          anchorOrigin={{ vertical: 'bottom', horizontal: 'right' }}
        >
          <Alert
            onClose={handleSuccessMessageClose}
            severity="success"
            variant="filled"
            sx={{ width: '100%' }}
          >
            {successMessage.message}
          </Alert>
        </Snackbar>

        {/* Loading Backdrop */}
        <Backdrop
          sx={{ color: '#fff', zIndex: (theme) => theme.zIndex.drawer + 1 }}
          open={isCreatingUser || isUpdatingUser || isDeletingUser}
        >
          <CircularProgress color="inherit" />
        </Backdrop>
      </Box>
    </Container>
  );
}