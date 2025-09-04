# User Management Frontend

A modern React TypeScript application for user management with Material UI design system and React Query for efficient data fetching.

## 🚀 Features

- **User Management**: Create, view, and delete users
- **Search Functionality**: Real-time search with debouncing
- **Pagination**: Efficient data loading with pagination
- **Responsive Design**: Mobile-first approach with Material UI
- **Type Safety**: Full TypeScript implementation
- **Data Fetching**: React Query for caching and synchronization
- **Form Validation**: React Hook Form with Zod validation
- **Modern UI**: Clean and intuitive Material UI components

## 🛠️ Tech Stack

- **Frontend Framework**: React 18 with TypeScript
- **Build Tool**: Vite
- **UI Library**: Material UI (MUI)
- **State Management**: React Query (TanStack Query)
- **Form Management**: React Hook Form
- **Validation**: Zod
- **Styling**: Emotion (CSS-in-JS)
- **Icons**: Material UI Icons

## 📋 Prerequisites

Before running this project, make sure you have:

- Node.js (version 18 or higher)
- npm or yarn package manager
- A modern web browser

## 🚀 Getting Started

### 1. Clone the repository

```bash
git clone <repository-url>
cd tech-test-indico-fe
```

### 2. Install dependencies

```bash
npm install
```

### 3. Start the development server

```bash
npm run dev
```

The application will be available at `http://localhost:5173`

### 4. Build for production

```bash
npm run build
```

### 5. Preview production build

```bash
npm run preview
```

## 📁 Project Structure

```
src/
├── app/                    # App configuration
│   ├── AppProviders.tsx    # React Query and Theme providers
│   └── queryClient.ts      # React Query configuration
├── components/             # Reusable components
│   ├── common/            # Common components
│   └── users/             # User-specific components
│       ├── AddUserDialog.tsx
│       ├── ConfirmDelete.tsx
│       ├── UserTable.tsx
│       └── UserToolbar.tsx
├── hooks/                  # Custom React hooks
│   └── useUsers.ts        # User management hooks
├── pages/                  # Page components
│   └── UsersPage.tsx      # Main users page
├── services/              # API services
│   └── usersApi.ts        # User API functions
├── types/                 # TypeScript type definitions
│   └── user.ts           # User-related types
└── theme/                 # Theme configuration
```

## 🔧 Available Scripts

- `npm run dev` - Start development server
- `npm run build` - Build for production
- `npm run preview` - Preview production build
- `npm run lint` - Run ESLint
- `npm run type-check` - Run TypeScript compiler check

## 🌐 API Integration

This application integrates with the JSONPlaceholder API for demonstration purposes:

- **Base URL**: `https://jsonplaceholder.typicode.com`
- **Endpoints**:
  - `GET /users` - Fetch users list
  - `POST /users` - Create new user
  - `DELETE /users/:id` - Delete user

## 📱 Features Overview

### User Table
- Display users in a paginated table
- Columns: ID, Name, Email, Company, Actions
- Responsive design with mobile support
- Loading states and error handling

### Search Functionality
- Real-time search by user name
- Debounced input (300ms delay)
- Clear search functionality
- Search results indication

### Add User Dialog
- Modal form for creating new users
- Form validation with Zod schema
- Required fields: Name and Email
- Real-time validation feedback

### Delete Confirmation
- Confirmation dialog before deletion
- User information display
- Warning messages
- Loading states during deletion

### Pagination
- Configurable rows per page (5, 10, 25, 50)
- Page navigation controls
- Total count display
- Efficient data loading

## 🎨 UI/UX Features

- **Material Design**: Following Material UI design principles
- **Responsive Layout**: Works on desktop, tablet, and mobile
- **Loading States**: Skeleton loaders and progress indicators
- **Error Handling**: User-friendly error messages
- **Success Feedback**: Toast notifications for actions
- **Accessibility**: ARIA labels and keyboard navigation

## 🔍 Code Quality

- **TypeScript**: Full type safety throughout the application
- **ESLint**: Code linting with recommended rules
- **Prettier**: Code formatting (can be configured)
- **Component Documentation**: JSDoc comments for all components
- **Error Boundaries**: Graceful error handling

## 🚀 Performance Optimizations

- **React Query**: Intelligent caching and background updates
- **Debounced Search**: Reduces API calls during typing
- **Memoization**: React.memo and useMemo for expensive operations
- **Code Splitting**: Lazy loading for better initial load times
- **Optimistic Updates**: Immediate UI feedback for better UX

## 🧪 Testing (Optional)

The project is set up to support testing with:

- **React Testing Library**: Component testing
- **Playwright**: End-to-end testing
- **Jest**: Unit testing framework

## 🔧 Configuration

### Environment Variables

Create a `.env` file in the root directory:

```env
VITE_API_BASE_URL=https://jsonplaceholder.typicode.com
```

### React Query Configuration

The React Query client is configured with:
- 30-second stale time
- 3 retry attempts with exponential backoff
- 5-minute garbage collection time
- No refetch on window focus

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Troubleshooting

### Common Issues

1. **Port already in use**: Change the port in `vite.config.ts`
2. **API errors**: Check network connection and API availability
3. **Build errors**: Ensure all dependencies are installed

### Development Tips

- Use React Developer Tools for debugging
- Enable React Query DevTools in development
- Check browser console for detailed error messages

## 📞 Support

If you encounter any issues or have questions, please:

1. Check the troubleshooting section
2. Search existing issues in the repository
3. Create a new issue with detailed information

---

**Built with ❤️ using React, TypeScript, and Material UI**
