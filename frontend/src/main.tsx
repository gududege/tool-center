import React from 'react'
import ReactDOM from 'react-dom/client'
import { ThemeProvider } from 'next-themes'
import App from './App'
import { StartupGuard } from './components/StartupGuard'
import { TranslationProvider } from './contexts/TranslationContext'
import { Toaster } from './components/ui'
import './index.css'

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <ThemeProvider attribute="class" defaultTheme="system" enableSystem disableTransitionOnChange>
      <TranslationProvider>
        <StartupGuard>
          <App />
        </StartupGuard>
      </TranslationProvider>
      {/* Global toast notifications (async operation feedback), follows the app light/dark theme */}
      <Toaster position="bottom-right" />
    </ThemeProvider>
  </React.StrictMode>,
)
