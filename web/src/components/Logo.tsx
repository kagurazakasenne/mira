import { useId } from 'react';

export function LogoMark({ size = 36 }: { size?: number }) {
  const rawId = useId();
  const id = `mira-g-${rawId.replace(/[^a-zA-Z0-9_-]/g, '')}`;
  return (
    <svg className="logo-mark" width={size} height={size} viewBox="0 0 40 40" aria-hidden="true">
      <defs>
        <linearGradient id={id} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#41cbc4" />
          <stop offset="0.55" stopColor="#12a0a0" />
          <stop offset="1" stopColor="#075f6d" />
        </linearGradient>
      </defs>
      <rect width="40" height="40" rx="11.5" fill={`url(#${id})`} />
      <rect x="0.5" y="0.5" width="39" height="39" rx="11" fill="none" stroke="rgba(255,255,255,.22)" />
      <circle cx="20" cy="20" r="10.1" fill="none" stroke="rgba(255,255,255,.96)" strokeWidth="2.1" />
      <circle cx="20" cy="20" r="3.9" fill="#fff" />
      <path
        d="M20 9.9v4M20 26.1v4M9.9 20h4M26.1 20h4M12.9 12.9l2.8 2.8M24.3 24.3l2.8 2.8M27.1 12.9l-2.8 2.8M15.7 24.3l-2.8 2.8"
        stroke="rgba(255,255,255,.92)"
        strokeWidth="1.75"
        strokeLinecap="round"
      />
    </svg>
  );
}
