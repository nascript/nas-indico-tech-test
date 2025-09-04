/**
 * User Table Component
 * Displays users in a Material UI table with pagination
 * Includes columns for ID, Name, Email, Company, and Actions
 */

import React, { useMemo } from 'react';
import {
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TablePagination,
  Paper,
  IconButton,
  Typography,
  Box,
  Chip,
  Skeleton,
  Alert,
  Tooltip,
} from '@mui/material';
import {
  Delete as DeleteIcon,
  Edit as EditIcon,
  Email as EmailIcon,
  Business as BusinessIcon,
} from '@mui/icons-material';
import type { UserTableProps, User } from '../../types/user';

/**
 * Table column definitions
 */
interface Column {
  id: keyof User | 'actions';
  label: string;
  minWidth?: number;
  align?: 'right' | 'left' | 'center';
  format?: (value: any) => string;
}

const columns: readonly Column[] = [
  {
    id: 'id',
    label: 'ID',
    minWidth: 70,
    align: 'center',
  },
  {
    id: 'name',
    label: 'Name',
    minWidth: 150,
  },
  {
    id: 'email',
    label: 'Email',
    minWidth: 200,
  },
  {
    id: 'company',
    label: 'Company',
    minWidth: 150,
  },
  {
    id: 'actions',
    label: 'Actions',
    minWidth: 100,
    align: 'center',
  },
];

/**
 * Loading skeleton row component
 */
function SkeletonRow(): React.JSX.Element {
  return (
    <TableRow>
      {columns.map((column) => (
        <TableCell key={column.id} align={column.align}>
          <Skeleton variant="text" width="80%" />
        </TableCell>
      ))}
    </TableRow>
  );
}

/**
 * Empty state component
 */
function EmptyState({ searchQuery }: { searchQuery?: string }): React.JSX.Element {
  return (
    <TableRow>
      <TableCell colSpan={columns.length} align="center" sx={{ py: 8 }}>
        <Box sx={{ textAlign: 'center' }}>
          <Typography variant="h6" color="text.secondary" gutterBottom>
            {searchQuery ? 'No users found' : 'No users available'}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {searchQuery
              ? `No users match "${searchQuery}". Try adjusting your search.`
              : 'Start by adding your first user.'}
          </Typography>
        </Box>
      </TableCell>
    </TableRow>
  );
}

/**
 * UserTable component for displaying user data
 * 
 * @param props - Component props
 * @returns JSX element
 */
export default function UserTable({
  users,
  loading = false,
  error,
  page,
  rowsPerPage,
  totalCount,
  onPageChange,
  onRowsPerPageChange,
  onEdit,
  onDelete,
  searchQuery,
}: UserTableProps): React.JSX.Element {
  /**
   * Memoized filtered users for current page
   */
  const displayedUsers = useMemo(() => {
    if (!users) return [];
    
    // Client-side pagination: slice users array based on current page and rows per page
    const startIndex = page * rowsPerPage;
    const endIndex = startIndex + rowsPerPage;
    return users.slice(startIndex, endIndex);
  }, [users, page, rowsPerPage]);

  /**
   * Handle page change
   */
  const handleChangePage = (
    _event: unknown,
    newPage: number,
  ): void => {
    onPageChange(newPage);
  };

  /**
   * Handle rows per page change
   */
  const handleChangeRowsPerPage = (
    event: React.ChangeEvent<HTMLInputElement>
  ): void => {
    onRowsPerPageChange(parseInt(event.target.value, 10));
  };

  /**
   * Handle edit user
   */
  const handleEdit = (user: User): void => {
    onEdit(user);
  };

  /**
   * Handle delete user
   */
  const handleDelete = (user: User): void => {
    onDelete(user);
  };

  /**
   * Render table cell content based on column
   */
  const renderCellContent = (column: Column, user: User): React.ReactNode => {
    switch (column.id) {
      case 'id':
        return (
          <Chip
            label={user.id}
            size="small"
            variant="outlined"
            sx={{ fontFamily: 'monospace' }}
          />
        );
      
      case 'name':
        return (
          <Typography variant="body2" fontWeight={500}>
            {user.name}
          </Typography>
        );
      
      case 'email':
        return (
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
            <EmailIcon fontSize="small" color="action" />
            <Typography variant="body2">
              {user.email}
            </Typography>
          </Box>
        );
      
      case 'company':
        return user.company ? (
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
            <BusinessIcon fontSize="small" color="action" />
            <Typography variant="body2">
              {user.company.name}
            </Typography>
          </Box>
        ) : (
          <Typography variant="body2" color="text.secondary" fontStyle="italic">
            No company
          </Typography>
        );
      
      case 'actions':
        return (
          <Box sx={{ display: 'flex', gap: 0.5 }}>
            <Tooltip title="Edit user">
              <IconButton
                onClick={() => handleEdit(user)}
                color="primary"
                size="small"
                aria-label={`Edit user ${user.name}`}
              >
                <EditIcon fontSize="small" />
              </IconButton>
            </Tooltip>
            <Tooltip title="Delete user">
              <IconButton
                onClick={() => handleDelete(user)}
                color="error"
                size="small"
                aria-label={`Delete user ${user.name}`}
              >
                <DeleteIcon fontSize="small" />
              </IconButton>
            </Tooltip>
          </Box>
        );
      
      default:
        return null;
    }
  };

  return (
    <Paper sx={{ width: '100%', overflow: 'hidden' }}>
      {/* Error Alert */}
      {error && (
        <Alert severity="error" sx={{ m: 2 }}>
          {error}
        </Alert>
      )}

      {/* Table Container */}
      <TableContainer sx={{ maxHeight: 600 }}>
        <Table stickyHeader aria-label="users table">
          {/* Table Header */}
          <TableHead>
            <TableRow>
              {columns.map((column) => (
                <TableCell
                  key={column.id}
                  align={column.align}
                  style={{ minWidth: column.minWidth }}
                  sx={{
                    fontWeight: 600,
                    backgroundColor: 'grey.50',
                  }}
                >
                  {column.label}
                </TableCell>
              ))}
            </TableRow>
          </TableHead>

          {/* Table Body */}
          <TableBody>
            {loading ? (
              // Loading skeletons
              Array.from({ length: rowsPerPage }).map((_, index) => (
                <SkeletonRow key={`skeleton-${index}`} />
              ))
            ) : displayedUsers.length === 0 ? (
              // Empty state
              <EmptyState searchQuery={searchQuery} />
            ) : (
              // User rows
              displayedUsers.map((user) => (
                <TableRow
                  hover
                  role="checkbox"
                  tabIndex={-1}
                  key={user.id}
                  sx={{
                    '&:hover': {
                      backgroundColor: 'action.hover',
                    },
                  }}
                >
                  {columns.map((column) => (
                    <TableCell key={column.id} align={column.align}>
                      {renderCellContent(column, user)}
                    </TableCell>
                  ))}
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </TableContainer>

      {/* Table Pagination */}
      <TablePagination
        rowsPerPageOptions={[5, 10, 25, 50]}
        component="div"
        count={totalCount}
        rowsPerPage={rowsPerPage}
        page={page}
        onPageChange={handleChangePage}
        onRowsPerPageChange={handleChangeRowsPerPage}
        labelRowsPerPage="Rows per page:"
        labelDisplayedRows={({ from, to, count }) =>
          `${from}–${to} of ${count !== -1 ? count : `more than ${to}`}`
        }
        sx={{
          borderTop: 1,
          borderColor: 'divider',
        }}
      />
    </Paper>
  );
}

/**
 * Export component props type for external use
 */
export type { UserTableProps };