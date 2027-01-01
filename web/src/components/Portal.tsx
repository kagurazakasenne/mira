import { createPortal } from 'react-dom';
import type { ReactNode } from 'react';

// Overlays (lightbox, dialogs, drop targets, immersive wall) must escape the
// page container: pages animate opacity on mount, which creates a stacking
// context and would otherwise trap fixed overlays underneath the top bar.
export function Portal({ children }: { children: ReactNode }) {
  return createPortal(children, document.body);
}
