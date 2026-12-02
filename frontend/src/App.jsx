import { createBrowserRouter, redirect, RouterProvider } from 'react-router';
import './App.css';
import { useUserContext } from './context/useUserContext';
import Posts from './Posts';
import { useMemo } from 'react';
import Layout from './layout/Layout';
import Login from './auth/Login';
import Register from './auth/Register';
import Forum from './forum/Forum';
import Diary from './diary/Diary';
import HomePage from './HomePage/HomePage';
import ForumCreate from './forum/ForumCreate';
import DiaryCreate from './diary/DiaryCreate';
import Search from './search/Search';
import { SEARCH_TYPES } from './constants';
import Challenge from './challenge/Challenge';
import CreateChallenge from './challenge/CreateChallenge';
import Diaries from './own/Diaries';
import Challenges from './own/Challenges';
import CreatedForums from './own/CreatedForums';
import ContributedForums from './own/ContributedForums';
import {
  getContributedChallenges,
  getContributedForums,
  getDiaries,
  getOwnedForums,
} from './rest/user';
import { createTheme, ThemeProvider } from '@mui/material';
import ErrorBoundary from './ErrorBoundary';
import NotFound from './NotFound';

const theme = createTheme({
  typography: {
    button: {
      textTransform: 'none',
    },
  },
});

function App() {
  const { logInWithToken } = useUserContext();

  async function protectRoute(_, next) {
    const token = sessionStorage.getItem('token');
    if (token) {
      try {
        await logInWithToken(token);
      } catch {
        sessionStorage.removeItem('token');
        return redirect('/login');
      }
      return await next();
    }
    return redirect('/login');
  }

  async function protectAuth(_, next) {
    const token = sessionStorage.getItem('token');
    if (token) {
      return redirect('/');
    }
    return await next();
  }

  const router = useMemo(
    () =>
      createBrowserRouter([
        {
          path: '/',
          element: <Layout />,
          ErrorBoundary: ErrorBoundary,
          children: [
            {
              index: true,
              middleware: [protectRoute],
              element: <HomePage />,
            },
            {
              path: 'users/:userId',
              middleware: [protectRoute],
              children: [
                {
                  index: true,
                  element: <HomePage />,
                },
                {
                  path: 'diaries',
                  element: <Diaries />,
                  loader: async ({ params }) => {
                    const diaries = await getDiaries(params.userId, -1);
                    return { diaries };
                  },
                },
                {
                  path: 'challenges',
                  element: <Challenges />,
                  loader: async ({ params }) => {
                    const challenges = await getContributedChallenges(
                      params.userId,
                      -1
                    );
                    return { challenges };
                  },
                },
                {
                  path: 'forums/created',
                  element: <CreatedForums />,
                  loader: async ({ params }) => {
                    const forums = await getOwnedForums(params.userId, -1);
                    return { forums };
                  },
                },
                {
                  path: 'forums/contributed',
                  element: <ContributedForums />,
                  loader: async ({ params }) => {
                    const forums = await getContributedForums(
                      params.userId,
                      -1
                    );
                    return { forums };
                  },
                },
              ],
            },
            {
              path: 'login',
              middleware: [protectAuth],
              element: <Login />,
            },
            {
              path: 'register',
              middleware: [protectAuth],
              element: <Register />,
            },
            {
              path: 'forums/:forumId',
              middleware: [protectRoute],
              element: <Forum />,
            },
            {
              path: 'forums/new',
              middleware: [protectRoute],
              element: <ForumCreate />,
            },
            {
              path: 'diaries/:diaryId',
              middleware: [protectRoute],
              element: <Diary />,
            },
            {
              path: 'diaries/new',
              middleware: [protectRoute],
              element: <DiaryCreate />,
            },
            {
              path: 'challenges/:challengeId',
              middleware: [protectRoute],
              element: <Challenge />,
            },
            {
              path: 'challenges/new',
              middleware: [protectRoute],
              element: <CreateChallenge />,
            },
            {
              path: 'users/change',
              middleware: [protectRoute],
              element: <Register />,
            },
            {
              path: 'search/*',
              middleware: [protectRoute],
              element: <Search />,
              loader: async ({ params }) => {
                const { '*': splat } = params;
                return { splat };
              },
            },
            {
              path: 'notfound',
              middleware: [protectRoute],
              element: <NotFound />,
            },
          ],
        },
      ]),
    []
  );

  return (
    <ThemeProvider theme={theme}>
      <RouterProvider router={router} />
    </ThemeProvider>
  );
}

export default App;
