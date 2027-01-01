import { useEffect } from 'react';
import { BrowserRouter, Navigate, Route, Routes, useLocation } from 'react-router-dom';
import { AlertCircle, RefreshCw } from 'lucide-react';
import { AppDataProvider, useAppData } from './context/AppDataContext';
import { ThemeProvider } from './context/ThemeContext';
import { ToastProvider } from './context/ToastContext';
import { Sidebar } from './components/Sidebar';
import { TopBar } from './components/TopBar';
import { MobileTabBar } from './components/MobileTabBar';
import { LogoMark } from './components/Logo';
import { HomePage } from './pages/HomePage';
import { AlbumsPage } from './pages/AlbumsPage';
import { AlbumDetailPage } from './pages/AlbumDetailPage';
import { TimePage } from './pages/TimePage';
import { LocationsPage } from './pages/LocationsPage';
import { LocationDetailPage } from './pages/LocationDetailPage';
import { SettingsPage } from './pages/SettingsPage';

function Splash() {
  return (
    <div className="splash" role="status" aria-label="正在打开 Mira">
      <div className="splash__mark">
        <LogoMark size={58} />
      </div>
      <div className="splash__name">Mira</div>
      <div className="splash__sub">弥光相册</div>
      <div className="splash__bar" aria-hidden="true">
        <span />
      </div>
    </div>
  );
}

function BootError({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div className="boot-error">
      <div className="state-card">
        <div className="state-card__icon state-card__icon--error">
          <AlertCircle size={24} />
        </div>
        <h2>暂时连不上 Mira</h2>
        <p>{message}</p>
        <button type="button" className="btn btn--primary" onClick={onRetry}>
          <RefreshCw size={15} />
          重新连接
        </button>
      </div>
    </div>
  );
}

function AppShell() {
  const location = useLocation();
  const isWall = location.pathname === '/';

  useEffect(() => {
    window.scrollTo(0, 0);
  }, [location.pathname]);

  return (
    <div className="app-shell">
      <Sidebar />
      <div className="app-main">
        <TopBar />
        <main className={`app-content${isWall ? ' app-content--wall' : ''}`} id="main">
          <Routes>
            <Route path="/" element={<HomePage />} />
            <Route path="/albums" element={<AlbumsPage />} />
            <Route path="/albums/:id" element={<AlbumDetailPage />} />
            <Route path="/time" element={<TimePage />} />
            <Route path="/locations" element={<LocationsPage />} />
            <Route path="/locations/:key" element={<LocationDetailPage />} />
            <Route path="/settings" element={<SettingsPage />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </main>
      </div>
      <MobileTabBar />
    </div>
  );
}

function Gate() {
  const { loading, error, refresh } = useAppData();
  if (loading) return <Splash />;
  if (error) return <BootError message={error} onRetry={() => void refresh()} />;
  return <AppShell />;
}

export default function App() {
  return (
    <BrowserRouter>
      <ThemeProvider>
        <ToastProvider>
          <AppDataProvider>
            <Gate />
          </AppDataProvider>
        </ToastProvider>
      </ThemeProvider>
    </BrowserRouter>
  );
}
