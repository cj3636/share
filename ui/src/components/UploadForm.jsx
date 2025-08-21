import React, { useState, useCallback, useMemo, useEffect } from 'react';
import { useDropzone } from 'react-dropzone';

function UploadForm({ config }) {
  const [file, setFile] = useState(null);
  const [progress, setProgress] = useState(0);
  const [error, setError] = useState('');
  const [uploading, setUploading] = useState(false);
  const [token, setToken] = useState('');

  useEffect(() => {
    try {
      const saved = localStorage.getItem('uploadToken')
      if (saved) setToken(saved)
      const urlToken = new URLSearchParams(window.location.search).get('token')
      if (urlToken) setToken(urlToken)
    } catch {}
  }, [])

  useEffect(() => {
    try { if (token) localStorage.setItem('uploadToken', token) } catch {}
  }, [token])

  const onDrop = useCallback(acceptedFiles => {
    setError('')
    setProgress(0)
    setFile(acceptedFiles?.[0] || null)
  }, []);

  const { getRootProps, getInputProps, isDragActive } = useDropzone({ onDrop, multiple: false });

  const humanSize = useMemo(() => file ? `${Math.round(file.size / 1024)} KB` : '', [file])

  const postChunk = async (blob, i, total, uuid) => {
    const formData = new FormData();
    formData.append('file', blob, file.name);
    formData.append('dzchunkindex', String(i));
    formData.append('dztotalchunkcount', String(total));
    formData.append('dzchunksize', String(blob.size));
    formData.append('dzuuid', uuid);

    const headers = token ? { 'Authorization': `Bearer ${token}` } : {}
    const res = await fetch('/upload', { method: 'POST', body: formData, headers });
    if (!res.ok) {
      const txt = await res.text().catch(() => '')
      throw new Error(txt || `Upload failed (chunk ${i+1}/${total})`)
    }
    return res
  }

  const handleUpload = async () => {
    setError('')
    if (!file) { setError('Please select a file to upload.'); return }
    if (config?.maxBytesPerFile && file.size > Number(config.maxBytesPerFile)) {
      setError(`File exceeds max size (${config.maxBytesPerFileHuman}).`)
      return
    }
    setUploading(true)
    setProgress(0)
    try {
      const chunkSize = 2_000_000 // ~2MB
      const totalChunks = Math.max(1, Math.ceil(file.size / chunkSize))
      const uuid = crypto?.randomUUID ? crypto.randomUUID() : Math.random().toString(36).slice(2)
      let uploadedBytes = 0
      let finalId = ''

      if (totalChunks === 1) {
        // Single request path
        const formData = new FormData();
        formData.append('file', file)
        const headers = token ? { 'Authorization': `Bearer ${token}` } : {}
        const res = await fetch('/upload', { method: 'POST', body: formData, headers })
        if (!res.ok) throw new Error(await res.text())
        const data = await res.json().catch(() => ({}))
        finalId = data?.id || ''
        setProgress(100)
      } else {
        for (let i = 0; i < totalChunks; i++) {
          const start = i * chunkSize
          const end = Math.min(start + chunkSize, file.size)
          const blob = file.slice(start, end)
          const res = await postChunk(blob, i, totalChunks, uuid)
          uploadedBytes = end
          setProgress(Math.round((uploadedBytes / file.size) * 100))
          if (i === totalChunks - 1) {
            const data = await res.json().catch(() => ({}))
            finalId = data?.id || ''
          }
        }
      }

      if (finalId) {
        window.location.assign(`/${finalId}`)
        return
      }
      setError('Upload finished but no file id returned.')
    } catch (e) {
      console.error(e)
      setError(e?.message || 'Upload failed')
    } finally {
      setUploading(false)
    }
  };

  return (
    <div className="bg-gray-800/60 border border-gray-700 p-6 rounded-lg shadow-lg">
      <div {...getRootProps()} className={`border-2 border-dashed rounded-lg p-8 text-center cursor-pointer transition-colors ${isDragActive ? 'border-green-500 bg-gray-700' : 'border-gray-600 hover:border-gray-500'}`}>
        <input {...getInputProps()} />
        {isDragActive ? (
          <p className="text-green-400">Drop the file here ...</p>
        ) : (
          <p>Drag & drop a file here, or click to select one</p>
        )}
        <p className="text-sm text-gray-400 mt-2">Max file size: {config?.maxBytesPerFileHuman}</p>
      </div>

      {file && (
        <div className="mt-4">
          <h4 className="font-semibold mb-2">Selected file:</h4>
          <div className="flex items-center justify-between bg-gray-900 rounded p-3 border border-gray-700">
            <span>{file.name}</span>
            <span className="text-gray-400">{humanSize}</span>
          </div>
        </div>
      )}

      {uploading && (
        <div className="mt-4">
          <div className="w-full bg-gray-900 rounded h-2">
            <div className="h-2 rounded bg-green-500 transition-all" style={{ width: `${progress}%` }} />
          </div>
          <div className="text-sm text-gray-400 mt-1">{progress}%</div>
        </div>
      )}

      {error && (
        <div className="mt-4 bg-red-900/30 border border-red-700 text-red-200 px-4 py-2 rounded">{error}</div>
      )}

      <div className="mt-6 grid gap-3 sm:flex sm:items-center sm:justify-between">
        <div className="flex items-center gap-2">
          <label className="text-sm text-gray-300" htmlFor="upload-token">Upload token (optional)</label>
          <input id="upload-token" type="text" value={token} onChange={e => setToken(e.target.value)} placeholder="Bearer token" className="bg-gray-900 border border-gray-700 rounded px-2 py-1 text-sm focus:outline-none focus:ring-1 focus:ring-green-500" />
        </div>
        <div className="text-center">
          <button disabled={!file || uploading} onClick={handleUpload} className={`bg-green-600 hover:bg-green-700 disabled:opacity-50 text-white font-semibold py-2 px-6 rounded transition-colors`}>
            {uploading ? 'Uploading…' : 'Upload'}
          </button>
        </div>
      </div>
    </div>
  );
}

export default UploadForm;
