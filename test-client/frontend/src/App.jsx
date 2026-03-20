import { useState, useEffect } from 'react'

function App() {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetch('/api/me')
      .then(res => {
        if (res.ok) return res.json()
        throw new Error('not authenticated')
      })
      .then(setUser)
      .catch(() => setUser(null))
      .finally(() => setLoading(false))
  }, [])

  const handleLogin = async () => {
    const res = await fetch('/api/auth/url')
    const { url } = await res.json()
    window.location.href = url
  }

  const handleLogout = async () => {
    await fetch('/api/logout', { method: 'POST' })
    setUser(null)
  }

  if (loading) {
    return <div className="container"><p className="loading">Loading...</p></div>
  }

  if (!user) {
    return (
      <div className="container">
        <h1>OIDC Test Client</h1>
        <p style={{ marginBottom: 24, color: '#666' }}>
          Sign in with the OIDC server to view your profile and rights.
        </p>
        <button className="login-btn" onClick={handleLogin}>
          Войти через OIDC
        </button>
      </div>
    )
  }

  return (
    <div className="container">
      <h1>OIDC Test Client</h1>
      <div className="user-info">
        <p className="label">Name</p>
        <p>{user.name}</p>
        <p className="label" style={{ marginTop: 12 }}>Email</p>
        <p>{user.email}</p>
        <p className="label" style={{ marginTop: 12 }}>Subject (sub)</p>
        <p>{user.sub}</p>

        {user.rights && user.rights.length > 0 && (
          <>
            <p className="label" style={{ marginTop: 20 }}>Rights</p>
            <table className="rights-table">
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Type</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                {user.rights.map((r, i) => (
                  <tr key={i}>
                    <td>{r.name}</td>
                    <td>{r.type}</td>
                    <td>{JSON.stringify(r.value)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </>
        )}
      </div>
      <button className="logout-btn" onClick={handleLogout}>
        Выйти
      </button>
    </div>
  )
}

export default App
