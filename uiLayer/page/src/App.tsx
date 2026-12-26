import { QueryClient, QueryClientProvider, useQuery } from '@tanstack/react-query'
import { createBrowserRouter, RouterProvider } from 'react-router'
import { loadConfig, RequestError } from './api/client'
import { RefreshContext } from './api/hooks'
import { PageTitle, Shell } from './components/Shell'
import { Problem, useLastError } from './components/ui'
import { Calls } from './pages/Calls'
import { Flows } from './pages/Flows'
import { Funnels } from './pages/Funnels'
import { Home } from './pages/Home'
import { Intelligence } from './pages/Intelligence'
import { Models } from './pages/Models'
import { Problems } from './pages/Problems'
import { SessionPage } from './pages/SessionPage'
import { Sessions } from './pages/Sessions'
import { System } from './pages/System'
import { Tools } from './pages/Tools'

const queries = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 2000,
      gcTime: 60_000,
      retry: (count, error) => count < 1 && !(error instanceof RequestError && (error.status === 400 || error.isStopped)),
      refetchOnWindowFocus: true,
    },
  },
})

function NotFound() {
  return <PageTitle title="This page doesn't exist">Choose another one from the menu.</PageTitle>
}

const router = createBrowserRouter([
  {
    element: <Shell />,
    errorElement: (
      <div className="p-6">
        <Problem error={new Error('Something on this page broke. Reload it to try again.')} />
      </div>
    ),
    children: [
      { path: '/', element: <Home /> },
      { path: '/sessions', element: <Sessions /> },
      { path: '/sessions/:sessionId', element: <SessionPage /> },
      { path: '/calls', element: <Calls /> },
      { path: '/problems', element: <Problems /> },
      { path: '/funnels', element: <Funnels /> },
      { path: '/flows', element: <Flows /> },
      { path: '/tools', element: <Tools /> },
      { path: '/models', element: <Models /> },
      { path: '/intelligence', element: <Intelligence /> },
      { path: '/system', element: <System /> },
      { path: '*', element: <NotFound /> },
    ],
  },
])

function Start() {
  const config = useQuery({ queryKey: ['config'], queryFn: loadConfig, staleTime: Infinity, refetchInterval: (query) => (query.state.data ? false : 2000) })
  const error = useLastError(config)
  if (error && !config.data) return <Problem error={error} />
  if (!config.data) return null
  return (
    <RefreshContext value={config.data.refresh_ms}>
      <RouterProvider router={router} />
    </RefreshContext>
  )
}

export function App() {
  return (
    <QueryClientProvider client={queries}>
      <Start />
    </QueryClientProvider>
  )
}
