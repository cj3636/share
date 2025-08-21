import React, { useEffect, useMemo, useState } from 'react';
import QRCode from 'react-qr-code';
import CopyLinkButton from './CopyLinkButton';
import Snackbar from './Snackbar';

export default function FileDetails({ page, config }) {
  const url = useMemo(() => page?.link ? page.link : '', [page])
  const [showQR, setShowQR] = useState(false)
  const [copied, setCopied] = useState(false)
  const [textPreview, setTextPreview] = useState(null)

  useEffect(() => {
    if (page?.id && page?.name) {
      try { localStorage.setItem(page.id, page.name) } catch {}
    }
  }, [page?.id, page?.name])

  useEffect(() => {
    const shouldFetchText = (page?.isText || page?.isASCII) && page?.size && page.size < 10_000_000
    if (!shouldFetchText || !page?.link) return
    let aborted = false
    fetch(page.link)
      .then(r => r.ok ? r.text() : '')
      .then(t => { if (!aborted) setTextPreview(t) })
      .catch(() => {})
    return () => { aborted = true }
  }, [page?.link, page?.isText, page?.isASCII, page?.size])

  if (!page?.name) return null

  const permalink = `/${page.id}`
  const fullURL = `${config.publicURL}${permalink}/${page.name}`

  return (
    <section className="bg-gray-800/60 border border-gray-700 rounded-lg p-6 space-y-4">
      {page.error ? (
        <div className="text-red-400">{page.error}</div>
      ) : null}
      <div className="flex flex-col md:flex-row md:items-center md:justify-between gap-2">
        <div className="text-lg">
          <a href={url} download className="text-green-400 hover:text-green-300">Download {page.name}</a>
          <span className="text-gray-400"> ({page.sizeHuman}, permalink: </span>
          <a href={permalink} className="text-green-400 hover:text-green-300" target="_blank" rel="noreferrer">/{page.id}</a>
          <span className="text-gray-400">)</span>
        </div>
        <div className="flex items-center gap-2">
          <CopyLinkButton url={fullURL} onCopied={() => setCopied(true)} />
          <button onClick={() => setShowQR(v => !v)} className="bg-gray-700 hover:bg-gray-600 text-white px-3 py-1 rounded">
            {showQR ? 'Hide QR' : 'Show QR'}
          </button>
        </div>
      </div>

      {showQR && (
        <div className="flex justify-center py-4">
          <div className="bg-white p-3 rounded">
            <QRCode value={typeof window !== 'undefined' ? window.location.href : fullURL} size={192} />
          </div>
        </div>
      )}

      <div className="space-y-4">
        {page.isImage && (
          <img src={url} alt={page.name} className="max-w-full rounded" />
        )}
        {page.isVideo && (
          <video controls className="w-full rounded">
            <source src={url} type={page.contentType} />
            Your browser does not support the video tag.
          </video>
        )}
        {page.isAudio && (
          <audio controls className="w-full">
            <source src={url} type={page.contentType} />
            Your browser does not support the audio element.
          </audio>
        )}
        {textPreview && (
          <pre className="bg-gray-900 p-4 rounded overflow-auto text-sm whitespace-pre-wrap"><code>{textPreview}</code></pre>
        )}
      </div>

      <div className="text-sm text-gray-300 space-y-1">
        <p>Uploaded {page.modifiedHuman}.</p>
        {page.timeToDeletionHuman ? (
          <p>Automatic deletion in <em>{page.timeToDeletionHuman}</em>. <a className="text-green-400 hover:text-green-300" href={`/delete/${page.id}`}>Delete now</a>.</p>
        ) : null}
      </div>

      <Snackbar open={copied} onClose={() => setCopied(false)} message={<span>Copied<br />{fullURL}<br />to clipboard</span>} />
    </section>
  )
}
