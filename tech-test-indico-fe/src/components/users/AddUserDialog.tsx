/**
 * Add User Dialog Component
 * Modal dialog for adding new users with form validation
 * Uses react-hook-form for form management and validation
 */

import React, { useEffect } from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Button,
  Stack,
  Typography,
  IconButton,
  Box,
  Alert,
} from '@mui/material';
import {
  Close as CloseIcon,
  Person as PersonIcon,
} from '@mui/icons-material';
import { useForm, Controller } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import type { AddUserDialogProps, UserFormData } from '../../types/user';

/**
 * Validation schema for user form
 */
const userFormSchema = z.object({
  name: z
    .string()
    .min(1, 'Name is required')
    .min(2, 'Name must be at least 2 characters')
    .max(50, 'Name must be less than 50 characters')
    .regex(/^[a-zA-Z\s]+$/, 'Name can only contain letters and spaces'),
  email: z
    .string()
    .min(1, 'Email is required')
    .email('Please enter a valid email address')
    .max(100, 'Email must be less than 100 characters'),
});

/**
 * AddUserDialog component for creating new users
 * 
 * @param props - Component props
 * @returns JSX element
 */
export default function AddUserDialog({
  open,
  onClose,
  onSubmit,
  isLoading = false,
  error,
}: AddUserDialogProps): React.JSX.Element {
  const {
    control,
    handleSubmit,
    reset,
    formState: { errors, isValid, isDirty },
  } = useForm<UserFormData>({
    resolver: zodResolver(userFormSchema),
    defaultValues: {
      name: '',
      email: '',
    },
    mode: 'onChange',
  });

  /**
   * Reset form when dialog opens/closes
   */
  useEffect(() => {
    if (!open) {
      reset();
    }
  }, [open, reset]);

  /**
   * Handle form submission
   */
  const handleFormSubmit = (data: UserFormData): void => {
    onSubmit(data);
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
          minHeight: 400,
        },
      }}
    >
      {/* Dialog Header */}
      <DialogTitle
        sx={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          pb: 1,
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
          <PersonIcon color="primary" />
          <Typography variant="h6" component="span">
            Add New User
          </Typography>
        </Box>
        <IconButton
          onClick={handleClose}
          disabled={isLoading}
          size="small"
          aria-label="Close dialog"
        >
          <CloseIcon />
        </IconButton>
      </DialogTitle>

      {/* Dialog Content */}
      <DialogContent sx={{ pt: 2 }}>
        <form onSubmit={handleSubmit(handleFormSubmit)} id="add-user-form">
          <Stack spacing={3}>
            {/* Error Alert */}
            {error && (
              <Alert severity="error" sx={{ mb: 2 }}>
                {error}
              </Alert>
            )}

            {/* Name Field */}
            <Controller
              name="name"
              control={control}
              render={({ field }) => (
                <TextField
                  {...field}
                  label="Full Name"
                  placeholder="Enter user's full name"
                  fullWidth
                  required
                  error={!!errors.name}
                  helperText={errors.name?.message}
                  disabled={isLoading}
                  autoFocus
                  InputLabelProps={{
                    shrink: true,
                  }}
                />
              )}
            />

            {/* Email Field */}
            <Controller
              name="email"
              control={control}
              render={({ field }) => (
                <TextField
                  {...field}
                  label="Email Address"
                  placeholder="Enter user's email address"
                  type="email"
                  fullWidth
                  required
                  error={!!errors.email}
                  helperText={errors.email?.message}
                  disabled={isLoading}
                  InputLabelProps={{
                    shrink: true,
                  }}
                />
              )}
            />

            {/* Form Info */}
            <Typography variant="body2" color="text.secondary">
              All fields are required. The user will be added to the system immediately.
            </Typography>
          </Stack>
        </form>
      </DialogContent>

      {/* Dialog Actions */}
      <DialogActions sx={{ px: 3, pb: 3, pt: 1 }}>
        <Button
          onClick={handleClose}
          disabled={isLoading}
          color="inherit"
        >
          Cancel
        </Button>
        <Button
          type="submit"
          form="add-user-form"
          variant="contained"
          disabled={!isValid || !isDirty || isLoading}
          sx={{ minWidth: 100 }}
        >
          {isLoading ? 'Adding...' : 'Add User'}
        </Button>
      </DialogActions>
    </Dialog>
  );
}

/**
 * Export component props type for external use
 */
export type { AddUserDialogProps };