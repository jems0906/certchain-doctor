import { useEffect, useState } from 'react'

const failureOptions = [
  'expired_certificate',
  'missing_intermediate',
  'wrong_san',
  'wrong_eku',
  'untrusted_root',
  'server_cert_used_as_client',
  'client_cert_missing',
  'clock_skew',
]

async function generateBundle() {
  const response = await fetch('/api/generate')
  if (!response.ok) {
    throw new Error('Failed to generate certificate bundle')
  }
  return response.json()
}

async function diagnoseFailure(failureType) {
  const response = await fetch('/api/diagnose', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ failureType }),
  })
  if (!response.ok) {
    throw new Error('Failed to diagnose certificate failure')
  }
  return response.json()
}

export default function App() {
  const [bundle, setBundle] = useState(null)
  const [selectedFailure, setSelectedFailure] = useState(failureOptions[0])
  const [diagnosis, setDiagnosis] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    loadBundle()
  }, [])

  async function loadBundle() {
    try {
      const data = await generateBundle()
      setBundle(data)
      const result = await diagnoseFailure(selectedFailure)
      setDiagnosis(result)
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleFailureChange(event) {
    const value = event.target.value
    setSelectedFailure(value)
    try {
      const result = await diagnoseFailure(value)
      setDiagnosis(result)
    } catch (err) {
      setError(err.message)
    }
  }

  return (
    <div className="app-shell">
      <header className="topbar">
        <div>
          <p className="eyebrow">Smallstep-style TLS troubleshooting lab</p>
          <h1>CertChain Doctor</h1>
        </div>
      </header>

      <main className="content-grid">
        <section className="panel">
          <h2>Certificate hierarchy</h2>
          {error ? <p className="error">{error}</p> : null}
          {bundle ? (
            <div className="bundle-grid">
              <div><strong>Root CN:</strong> {bundle.rootCn}</div>
              <div><strong>Intermediate CN:</strong> {bundle.intermediateCn}</div>
              <div className="cert-box">
                <h3>Server cert</h3>
                <pre>{bundle.serverCertPem.slice(0, 250)}...</pre>
              </div>
              <div className="cert-box">
                <h3>Client cert</h3>
                <pre>{bundle.clientCertPem.slice(0, 250)}...</pre>
              </div>
            </div>
          ) : (
            <p>Generating demo certificates…</p>
          )}
        </section>

        <section className="panel">
          <h2>Failure selector</h2>
          <label htmlFor="failure-select">Choose a scenario</label>
          <select id="failure-select" value={selectedFailure} onChange={handleFailureChange}>
            {failureOptions.map((option) => (
              <option key={option} value={option}>{option}</option>
            ))}
          </select>
          {diagnosis ? (
            <div className="diagnosis-box">
              <h3>{diagnosis.title}</h3>
              <p>{diagnosis.summary}</p>
              <p>{diagnosis.explanation}</p>
              <ul>
                {diagnosis.fixes.map((fix) => (
                  <li key={fix}>{fix}</li>
                ))}
              </ul>
              <h4>Commands</h4>
              <ul>
                {diagnosis.commands.map((cmd) => (
                  <li key={cmd}>{cmd}</li>
                ))}
              </ul>
            </div>
          ) : null}
        </section>
      </main>
    </div>
  )
}
