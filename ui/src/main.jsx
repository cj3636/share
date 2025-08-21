import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App.jsx'
import './index.css'

const rootEl = document.getElementById('root')
const d = rootEl?.dataset || {}
const config = {
  publicURL: d.publicUrl || '',
  maxBytesPerFile: Number(d.maxBytesPerFile || 0),
  maxBytesPerFileHuman: d.maxBytesPerFileHuman || '',
  minutesPerGigabyte: Number(d.minutesPerGigabyte || 0),
}
const parseBool = (v) => String(v).toLowerCase() === 'true'
const page = {
  id: d.id || '',
  name: d.name || '',
  link: d.link || '',
  size: Number(d.size || 0),
  sizeHuman: d.sizeHuman || '',
  contentType: d.contentType || '',
  modified: d.modified || '',
  modifiedHuman: d.modifiedHuman || '',
  timeToDeletionHuman: d.timeToDeletionHuman || '',
  isImage: parseBool(d.isImage),
  isText: parseBool(d.isText),
  isAudio: parseBool(d.isAudio),
  isVideo: parseBool(d.isVideo),
  isASCII: parseBool(d.isAscii),
  error: d.error || '',
}

ReactDOM.createRoot(rootEl).render(
  <React.StrictMode>
    <App config={config} page={page} />
  </React.StrictMode>,
)
