import React, { useEffect, useState } from 'react';

export default function History() {
  const [items, setItems] = useState([])

  useEffect(() => {
    let mounted = true
    const keys = []
    try {
      for (let i = 0; i < localStorage.length; i++) {
        const id = localStorage.key(i)
        const name = localStorage.getItem(id)
        if (!id || !name) continue
        keys.push({ id, name })
      }
    } catch {}

    const check = async ({ id, name }) => {
      try {
        const res = await fetch(`/exists/${encodeURIComponent(id)}/${encodeURIComponent(name)}`)
        const data = await res.json()
        if (mounted && data?.exists === 'yes') {
          setItems(prev => [...prev.filter(x => x.id !== id), { id: data.id, name: data.name }])
        } else if (mounted) {
          try { localStorage.removeItem(id) } catch {}
        }
      } catch {}
    }

    keys.forEach(check)
    return () => { mounted = false }
  }, [])

  if (!items.length) return null
  return (
    <section className="bg-gray-800/60 border border-gray-700 rounded-lg p-6">
      <p className="mb-2">Previous files:</p>
      <div className="flex flex-wrap gap-3">
        {items.map(({ id, name }) => (
          <div key={id}>
            <a className="text-green-400 hover:text-green-300" href={`/${id}/${name}`}>{name}</a>
          </div>
        ))}
      </div>
    </section>
  )
}
