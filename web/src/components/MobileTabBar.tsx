import { NavLink } from 'react-router-dom';
import { CalendarDays, Images, LayoutGrid, MapPin } from 'lucide-react';

export function MobileTabBar() {
  const cls = ({ isActive }: { isActive: boolean }) => `mobile-tab${isActive ? ' is-active' : ''}`;
  return (
    <nav className="mobile-tabbar" aria-label="底部导航">
      <NavLink to="/" end className={cls}>
        <LayoutGrid size={20} strokeWidth={1.9} />
        <span>照片墙</span>
      </NavLink>
      <NavLink to="/albums" className={cls}>
        <Images size={20} strokeWidth={1.9} />
        <span>相册</span>
      </NavLink>
      <NavLink to="/time" className={cls}>
        <CalendarDays size={20} strokeWidth={1.9} />
        <span>时间</span>
      </NavLink>
      <NavLink to="/locations" className={cls}>
        <MapPin size={20} strokeWidth={1.9} />
        <span>地点</span>
      </NavLink>
    </nav>
  );
}
