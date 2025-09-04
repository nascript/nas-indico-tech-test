/**
 * User Toolbar Component
 * Provides search functionality and add user button
 * Implements debounced search for better performance
 */

import React, { useState, useCallback, useEffect } from 'react';
import {
  Stack,
  TextField,
  Button,
  InputAdornment,
  Typography,
  Box,
} from '@mui/material';
import {
  Search as SearchIcon,
  Add as AddIcon,
  Clear as ClearIcon,
} from '@mui/icons-material';
import type { UserToolbarProps } from '../../types/user';

/**
 * Debounce delay for search input (in milliseconds)
 */
const SEARCH_DEBOUNCE_DELAY = 300;

/**
 * UserToolbar component for search and add functionality
 * 
 * @param props - Component props
 * @returns JSX element
 */
export default function UserToolbar({ onSearch, onAdd, searchValue = '' }: UserToolbarProps): React.JSX.Element {
  const [searchQuery, setSearchQuery] = useState<string>(searchValue);
  const [debouncedQuery, setDebouncedQuery] = useState<string>(searchValue);

  // Sync with external searchValue prop (from URL parameters)
  useEffect(() => {
    setSearchQuery(searchValue);
    setDebouncedQuery(searchValue);
  }, [searchValue]);

  // Debounce search query to avoid excessive API calls
  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedQuery(searchQuery);
    }, SEARCH_DEBOUNCE_DELAY);

    return () => clearTimeout(timer);
  }, [searchQuery]);

  // Call onSearch when debounced query changes
  useEffect(() => {
    onSearch(debouncedQuery);
  }, [debouncedQuery, onSearch]);

  /**
   * Handle search input change
   */
  const handleSearchChange = useCallback(
    (event: React.ChangeEvent<HTMLInputElement>) => {
      setSearchQuery(event.target.value);
    },
    []
  );

  /**
   * Clear search input
   */
  const handleClearSearch = useCallback(() => {
    setSearchQuery('');
    setDebouncedQuery('');
  }, []);

  /**
   * Handle add user button click
   */
  const handleAddClick = useCallback(() => {
    onAdd();
  }, [onAdd]);

  return (
    <Box sx={{ mb: 3 }}>
      {/* Header */}
      <Typography 
        variant="h4" 
        component="h1" 
        gutterBottom
        sx={{ 
          fontWeight: 600,
          color: 'primary.main',
          mb: 2
        }}
      >
        User Management
      </Typography>

      {/* Toolbar */}
      <Stack 
        direction={{ xs: 'column', sm: 'row' }} 
        spacing={2} 
        alignItems={{ xs: 'stretch', sm: 'center' }}
        justifyContent="space-between"
      >
        {/* Search Field */}
        <TextField
          label="Search by name"
          placeholder="Enter user name..."
          size="small"
          value={searchQuery}
          onChange={handleSearchChange}
          sx={{ 
            minWidth: { xs: '100%', sm: 300 },
            maxWidth: { xs: '100%', sm: 400 }
          }}
          InputProps={{
            startAdornment: (
              <InputAdornment position="start">
                <SearchIcon color="action" />
              </InputAdornment>
            ),
            endAdornment: searchQuery && (
              <InputAdornment position="end">
                <Button
                  size="small"
                  onClick={handleClearSearch}
                  sx={{ 
                    minWidth: 'auto',
                    p: 0.5,
                    color: 'action.active'
                  }}
                  aria-label="Clear search"
                >
                  <ClearIcon fontSize="small" />
                </Button>
              </InputAdornment>
            ),
          }}
        />

        {/* Add User Button */}
        <Button
          variant="contained"
          startIcon={<AddIcon />}
          onClick={handleAddClick}
          sx={{
            minWidth: { xs: '100%', sm: 'auto' },
            height: 40,
            px: 3,
          }}
        >
          Add User
        </Button>
      </Stack>

      {/* Search Results Info */}
      {debouncedQuery && (
        <Typography 
          variant="body2" 
          color="text.secondary" 
          sx={{ mt: 1 }}
        >
          Searching for: "{debouncedQuery}"
        </Typography>
      )}
    </Box>
  );
}

/**
 * Export component props type for external use
 */
export type { UserToolbarProps };