import { Link } from 'react-router-dom';
import { Loader2, Moon, Settings, Sun } from 'lucide-react';
import { useAppData } from '../context/AppDataContext';
import { useTheme } from '../context/ThemeContext';
import { LogoMark } from './Logo';

// The top bar is chrome only: brand on narrow screens, theme / settings actions.
// Page context lives in the sidebar / tab bar and each page carries exactly one
// title, so the bar no longer repeats the section name.
export function TopBar() {
  const { scan, scanning } = useAppData();
  const { resolved, toggle } = useTheme();

  return (
    <header className="topbar">
      <div className="topbar__left">
        <Link to="/" className="topbar__brand" aria-label="Mira 首页">
          <LogoMark size={28} />
          <span>Mira</span>
        </Link>
      </div>

      <div className="topbar__right">
        {scanning && scan && (
          <Link to="/settings" className="scan-pill" title="正在整理照片库">
            <Loader2 size={14} className="spin" />
            <span className="scan-pill__text">
              整理中 {scan.total > 0 ? `${scan.processed}/${scan.total}` : '…'}
            </span>
          </Link>
        )}
        <button
          type="button"
          className="icon-btn"
          onClick={toggle}
          aria-label={resolved === 'dark' ? '切换到浅色外观' : '切换到深色外观'}
          title={resolved === 'dark' ? '切换到浅色外观' : '切换到深色外观'}
        >
          {resolved === 'dark' ? <Sun size={18} strokeWidth={1.9} /> : <Moon size={18} strokeWidth={1.9} />}
        </button>
        <Link to="/settings" className="icon-btn topbar__settings" aria-label="设置" title="设置">
          <Settings size={18} strokeWidth={1.9} />
        </Link>
      </div>
    </header>
  );
}
