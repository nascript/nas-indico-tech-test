/**
 * Application providers wrapper
 * Combines React Query, Material UI theme, and other global providers
 */

import React from 'react';
import { QueryClientProvider } from '@tanstack/react-query';
import { ReactQueryDevtools } from '@tanstack/react-query-devtools';
import { CssBaseline, ThemeProvider, createTheme } from '@mui/material';
import { queryClient } from './queryClient';

/**
 * Material UI theme configuration
 * Using default theme with custom enhancements
 */
const theme = createTheme({
  palette: {
    mode: 'light',
    primary: {
      main: '#1976d2',
    },
    secondary: {
      main: '#dc004e',
    },
  },
  typography: {
    fontFamily: '"Roboto", "Helvetica", "Arial", sans-serif',
    h4: {
      fontWeight: 600,
    },
  },
  components: {
    MuiButton: {
      styleOverrides: {
        root: {
          textTransform: 'none',
          borderRadius: 8,
        },
      },
    },
    MuiPaper: {
      styleOverrides: {
        root: {
          borderRadius: 12,
        },
      },
    },
    MuiTableCell: {
      styleOverrides: {
        head: {
          fontWeight: 600,
          backgroundColor: '#f5f5f5',
        },
      },
    },
  },
});

/**
 * Props interface for AppProviders component
 */
interface AppProvidersProps {
  children: React.ReactNode;
}

/**
 * Main providers wrapper component
 * Wraps the entire application with necessary providers
 * 
 * @param props - Component props
 * @returns JSX element with all providers configured
 */
export default function AppProviders({ children }: AppProvidersProps): React.ReactElement {
  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <QueryClientProvider client={queryClient}>
        {children}
        {/* React Query DevTools - only shows in development */}
        <ReactQueryDevtools 
          initialIsOpen={false} 
          buttonPosition="bottom-right"
        />
      </QueryClientProvider>
    </ThemeProvider>
  );
}

/**
 * Export theme for potential use in other components
 */
export { theme };

/**
 * Export type for theme
 */
export type AppTheme = typeof theme;