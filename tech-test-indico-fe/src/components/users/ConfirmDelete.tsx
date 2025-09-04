/**
 * Confirm Delete Dialog Component
 * Modal dialog for confirming user deletion
 * Provides clear warning and confirmation actions
 */

import React from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  Typography,
  Box,
  Alert,
  Chip,
} from '@mui/material';
import {
  Warning as WarningIcon,
  Delete as DeleteIcon,
  Person as PersonIcon,
} from '@mui/icons-material';
import type { ConfirmDeleteProps } from '../../types/user';

/**
 * ConfirmDelete component for user deletion confirmation
 * 
 * @param props - Component props
 * @returns JSX element
 */
export default function ConfirmDelete({
  open,
  onClose,
  onConfirm,
  user,
  isLoading = false,
  error,
}: ConfirmDeleteProps): React.JSX.Element {
  /**
   * Handle confirm deletion
   */
  const handleConfirm = (): void => {
    if (user) {
      onConfirm(user.id);
    }
  };

  /**
   * Handle dialog close
   */
  const handleClose = (): void => {
    if (!isLoading) {
      onClose();
    }
  };

  /**
   * Handle escape key press
   */
  const handleKeyDown = (event: React.KeyboardEvent): void => {
    if (event.key === 'Escape' && !isLoading) {
      handleClose();
    }
  };

  return (
    <Dialog
      open={open}
      onClose={handleClose}
      maxWidth="sm"
      fullWidth
      onKeyDown={handleKeyDown}
      PaperProps={{
        sx: {
          borderRadius: 2,
        },
      }}
    >
      {/* Dialog Header */}
      <DialogTitle
        sx={{
          display: 'flex',
          alignItems: 'center',
          gap: 1,
          pb: 1,
        }}
      >
        <WarningIcon color="error" />
        <Typography variant="h6" component="span">
          Confirm Deletion
        </Typography>
      </DialogTitle>

      {/* Dialog Content */}
      <DialogContent sx={{ pt: 2 }}>
        {/* Error Alert */}
        {error && (
          <Alert severity="error" sx={{ mb: 3 }}>
            {error}
          </Alert>
        )}

        {/* Warning Message */}
        <Alert severity="warning" sx={{ mb: 3 }}>
          <Typography variant="body2">
            This action cannot be undone. The user will be permanently removed from the system.
          </Typography>
        </Alert>

        {/* User Information */}
        {user && (
          <Box
            sx={{
              p: 2,
              border: 1,
              borderColor: 'divider',
              borderRadius: 1,
              bgcolor: 'grey.50',
            }}
          >
            <Typography variant="subtitle2" gutterBottom>
              User to be deleted:
            </Typography>
            
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
              <PersonIcon fontSize="small" color="action" />
              <Typography variant="body1" fontWeight={500}>
                {user.name}
              </Typography>
            </Box>
            
            <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>
              {user.email}
            </Typography>
            
            {user.company && (
              <Chip
                label={user.company.name}
                size="small"
                variant="outlined"
                sx={{ fontSize: '0.75rem' }}
              />
            )}
            
            <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 1 }}>
              ID: {user.id}
            </Typography>
          </Box>
        )}

        {/* Confirmation Text */}
        <Typography variant="body1" sx={{ mt: 3, fontWeight: 500 }}>
          Are you sure you want to delete this user?
        </Typography>
      </DialogContent>

      {/* Dialog Actions */}
      <DialogActions sx={{ px: 3, pb: 3, pt: 1 }}>
        <Button
          onClick={handleClose}
          disabled={isLoading}
          color="inherit"
          size="large"
        >
          Cancel
        </Button>
        <Button
          onClick={handleConfirm}
          disabled={isLoading || !user}
          color="error"
          variant="contained"
          startIcon={<DeleteIcon />}
          size="large"
          sx={{ minWidth: 120 }}
        >
          {isLoading ? 'Deleting...' : 'Delete User'}
        </Button>
      </DialogActions>
    </Dialog>
  );
}

/**
 * Export component props type for external use
 */
export type { ConfirmDeleteProps };