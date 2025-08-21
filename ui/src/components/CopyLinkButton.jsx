import React from 'react';

export default function CopyLinkButton({ url, onCopied, className = '' }) {
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(url);
      onCopied?.();
    } catch (e) {
      console.error('Clipboard failed', e);
    }
  };
  return (
    <button onClick={copy} className={`bg-gray-700 hover:bg-gray-600 text-white px-3 py-1 rounded ${className}`}>
      Copy link
    </button>
  );
}
