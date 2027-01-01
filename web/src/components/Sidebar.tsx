import { useEffect, useState } from 'react';
import { Link, NavLink } from 'react-router-dom';
import {
  CalendarDays,
  HardDrive,
  Images,
  LayoutGrid,
  MapPin,
  PanelLeftClose,
  PanelLeftOpen,
  Settings,
} from 'lucide-react';
import { useAppData } from '../context/AppDataContext';
import { formatBytes } from '../lib/format';
import { LogoMark } from './Logo';

const STORAGE_KEY = 'mira.sidebar.collapsed';

function readCollapsed(): boolean {
  try {
    return window.localStorage.getItem(STORAGE_KEY) === '1';
  } catch {
    return false;
  }
}

export function Sidebar() {
  const { overview } = useAppData();
  const [collapsed, setCollapsed] = useState(readCollapsed);
  const navClass = ({ isActive }: { isActive: boolean }) => `nav-item${isActive ? ' is-active' : ''}`;
  // When the rail is collapsed the text labels are hidden, so each item needs
  // its own tooltip / accessible name to stay understandable.
  const label = (text: string) => (collapsed ? { title: text, 'aria-label': text } : {});

  useEffect(() => {
    try {
      window.localStorage.setItem(STORAGE_KEY, collapsed ? '1' : '0');
    } catch {
      /* private mode or storage disabled: the layout still works, just not remembered */
    }
  }, [collapsed]);

  return (
    <aside className={`sidebar${collapsed ? ' is-collapsed' : ''}`} aria-label="主导航">
      <div className="sidebar__brand">
        <Link to="/" className="brand-link" {...label('Mira · 弥光相册')}>
          <LogoMark size={38} />
          <div className="brand-text">
            <span className="brand-name">Mira</span>
            <span className="brand-sub">弥光相册</span>
          </div>
        </Link>
        <button
          type="button"
          className="sidebar__toggle"
          onClick={() => setCollapsed((v) => !v)}
          aria-label={collapsed ? '展开侧边栏' : '收起侧边栏'}
          aria-expanded={!collapsed}
          title={collapsed ? '展开侧边栏' : '收起侧边栏'}
        >
          {collapsed ? <PanelLeftOpen size={17} strokeWidth={1.9} /> : <PanelLeftClose size={17} strokeWidth={1.9} />}
        </button>
      </div>

      <nav className="sidebar__nav">
        <div className="nav-label">浏览</div>
        <NavLink to="/" end className={navClass} {...label('照片墙')}>
          <LayoutGrid size={18} strokeWidth={1.9} />
          <span>照片墙</span>
        </NavLink>
        <NavLink to="/albums" className={navClass} {...label('相册')}>
          <Images size={18} strokeWidth={1.9} />
          <span>相册</span>
          {overview && overview.album_count > 0 && <span className="nav-count">{overview.album_count}</span>}
        </NavLink>
        <NavLink to="/time" className={navClass} {...label('时间')}>
          <CalendarDays size={18} strokeWidth={1.9} />
          <span>时间</span>
        </NavLink>
        <NavLink to="/locations" className={navClass} {...label('地点')}>
          <MapPin size={18} strokeWidth={1.9} />
          <span>地点</span>
        </NavLink>
      </nav>

      <div className="sidebar__foot">
        <div className="hdd-card">
          <div className="hdd-card__icon">
            <HardDrive size={16} strokeWidth={1.9} />
          </div>
          <div className="hdd-card__text">
            <div className="hdd-card__title">机械盘友好</div>
            <p>索引与缩略图常驻固态盘，照片墙轮换不读原图。</p>
            {overview && (
              <div className="hdd-card__stats">
                {overview.photo_count} 张 · {formatBytes(overview.cache.total_bytes)} 缓存
              </div>
            )}
          </div>
        </div>
        <NavLink to="/settings" className={navClass} {...label('设置')}>
          <Settings size={18} strokeWidth={1.9} />
          <span>设置</span>
        </NavLink>
      </div>
    </aside>
  );
}
