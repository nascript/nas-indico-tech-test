/**
 * Edit User Dialog Component
 * Modal dialog for editing existing users with form validation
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
  Edit as EditIcon,
} from '@mui/icons-material';
import { useForm, Controller } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import type { EditUserDialogProps, UserFormData } from '../../types/user';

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
 * EditUserDialog component for updating existing users
 * 
 * @param props - Component props
 * @returns JSX element
 */
export default function EditUserDialog({
  open,
  onClose,
  onSubmit,
  user,
  isLoading = false,
  error,
}: EditUserDialogProps): React.JSX.Element {
  /**
   * Form management with react-hook-form
   */
  const {
    control,
    handleSubmit,
    reset,
    formState: { errors, isValid, isDirty },
  } = useForm<UserFormData>({
    resolver: zodResolver(userFormSchema),
    mode: 'onChange',
    defaultValues: {
      name: '',
      email: '',
    },
  });

  /**
   * Reset form when dialog opens/closes or user changes
   */
  useEffect(() => {
    if (open && user) {
      reset({
        name: user.name,
        email: user.email,
      });
    } else if (!open) {
      reset({
        name: '',
        email: '',
      });
    }
  }, [open, user, reset]);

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

  return (
    <Dialog
      open={open}
      onClose={handleClose}
      maxWidth="sm"
      fullWidth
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
          borderBottom: 1,
          borderColor: 'divider',
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
          <EditIcon color="primary" />
          <Typography variant="h6" component="span">
            Edit User
          </Typography>
        </Box>
        <IconButton
          onClick={handleClose}
          disabled={isLoading}
          size="small"
          sx={{ color: 'text.secondary' }}
        >
          <CloseIcon />
        </IconButton>
      </DialogTitle>

      {/* Dialog Content */}
      <DialogContent sx={{ pt: 3 }}>
        {/* Error Alert */}
        {error && (
          <Alert severity="error" sx={{ mb: 2 }}>
            {error}
          </Alert>
        )}

        {/* User Info */}
        {user && (
          <Box sx={{ mb: 3, p: 2, bgcolor: 'grey.50', borderRadius: 1 }}>
            <Typography variant="subtitle2" color="text.secondary" gutterBottom>
              Editing User ID: {user.id}
            </Typography>
            {user.company && (
              <Typography variant="caption" color="text.secondary">
                Company: {user.company.name}
              </Typography>
            )}
          </Box>
        )}

        {/* Form */}
        <Stack spacing={3}>
          {/* Name Field */}
          <Controller
            name="name"
            control={control}
            render={({ field }) => (
              <TextField
                {...field}
                label="Full Name"
                placeholder="Enter user's full name"
                error={!!errors.name}
                helperText={errors.name?.message}
                disabled={isLoading}
                fullWidth
                variant="outlined"
                InputProps={{
                  sx: { borderRadius: 1 },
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
                error={!!errors.email}
                helperText={errors.email?.message}
                disabled={isLoading}
                fullWidth
                variant="outlined"
                InputProps={{
                  sx: { borderRadius: 1 },
                }}
              />
            )}
          />
        </Stack>
      </DialogContent>

      {/* Dialog Actions */}
      <DialogActions
        sx={{
          px: 3,
          pb: 3,
          pt: 2,
          borderTop: 1,
          borderColor: 'divider',
          gap: 1,
        }}
      >
        <Button
          onClick={handleClose}
          disabled={isLoading}
          variant="outlined"
          sx={{ minWidth: 100 }}
        >
          Cancel
        </Button>
        <Button
          onClick={handleSubmit(handleFormSubmit)}
          disabled={!isValid || !isDirty || isLoading}
          variant="contained"
          sx={{ minWidth: 100 }}
        >
          {isLoading ? 'Updating...' : 'Update User'}
        </Button>
      </DialogActions>
    </Dialog>
  );
}