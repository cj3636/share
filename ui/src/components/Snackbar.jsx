import React, { useEffect } from 'react';

export default function Snackbar({ open, message, onClose, duration = 3000 }) {
  useEffect(() => {
    if (!open) return;
    const t = setTimeout(() => onClose?.(), duration);
    return () => clearTimeout(t);
  }, [open, duration, onClose]);

  return (
    <div className={`fixed inset-x-0 top-4 z-50 flex justify-center transition-all ${open ? '' : 'pointer-events-none'}`}>
      <div className={`rounded bg-gray-800 text-white px-4 py-2 shadow-lg border border-gray-700 ${open ? 'opacity-100 scale-100' : 'opacity-0 scale-95'}`}>
        <span className="text-sm">{message}</span>
      </div>
    </div>
  );
}
