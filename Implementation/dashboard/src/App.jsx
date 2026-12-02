import { useEffect, useMemo, useState } from 'react'
import './App.css'

function App() {
  const [jobs, setJobs] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [selectedJob, setSelectedJob] = useState(null)
  const [attempts, setAttempts] = useState([])
  const [attemptsLoading, setAttemptsLoading] = useState(false)
  const [showForm, setShowForm] = useState(false)
  const [jobName, setJobName] = useState('')
  const [payload, setPayload] = useState('{"email":"test@example.com"}')
  const [submitting, setSubmitting] = useState(false)
  const [message, setMessage] = useState('')
  const [search, setSearch] = useState('')
  const [statusFilter, setStatusFilter] = useState('ALL')
  const [lastUpdated, setLastUpdated] = useState(null)

  async function fetchJobs() {
    try {
      const response = await fetch('/api/jobs')
      if (!response.ok) throw new Error('Could not load jobs')
      const data = await response.json()
      setJobs(Array.isArray(data) ? data : [])
      setError('')
      setLastUpdated(new Date())
    } catch (err) {
      setError(err.message || 'Unable to connect to Ledger API')
    } finally {
      setLoading(false)
    }
  }

  async function fetchAttempts(job) {
    setSelectedJob(job)
    setAttempts([])
    setAttemptsLoading(true)
    try {
      const response = await fetch(`/api/jobs/${job.job_id}/attempts`)
      if (!response.ok) throw new Error('Could not load attempt history')
      const data = await response.json()
      setAttempts(Array.isArray(data) ? data : [])
    } catch (err) {
      setError(err.message)
    } finally {
      setAttemptsLoading(false)
    }
  }

  async function submitJob(event) {
    event.preventDefault()
    setSubmitting(true)
    setMessage('')
    setError('')

    try {
      const parsedPayload = JSON.parse(payload)
      const response = await fetch('/api/jobs', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ job_name: jobName, payload: parsedPayload }),
      })
      const result = await response.json()

      if (!response.ok) throw new Error(result.error || 'Job submission failed')

      setMessage('Your job was submitted successfully.')
      setJobName('')
      setPayload('{"email":"test@example.com"}')
      setShowForm(false)
      await fetchJobs()
    } catch (err) {
      setError(err instanceof SyntaxError ? 'Payload must be valid JSON.' : err.message)
    } finally {
      setSubmitting(false)
    }
  }

  useEffect(() => {
    fetchJobs()
    const interval = setInterval(fetchJobs, 10000)
    return () => clearInterval(interval)
  }, [])

  const total = jobs.length
  const count = (status) => jobs.filter(job => job.status === status).length
  const queued = count('QUEUED')
  const running = count('RUNNING')
  const succeeded = count('SUCCEEDED')
  const failed = count('FAILED')
  const deadLetter = count('DEAD_LETTER')
  const retrying = count('RETRYING')

  const filteredJobs = useMemo(() => {
    return jobs.filter(job => {
      const matchesSearch =
        (job.job_name || '').toLowerCase().includes(search.toLowerCase()) ||
        (job.job_id || '').toLowerCase().includes(search.toLowerCase())
      const matchesStatus = statusFilter === 'ALL' || job.status === statusFilter
      return matchesSearch && matchesStatus
    })
  }, [jobs, search, statusFilter])

  const successRate = total ? Math.round((succeeded / total) * 100) : 0
  const chartTotal = total || 1
  const chartStyle = {
    background: `conic-gradient(
      #8b7cff 0% ${(succeeded / chartTotal) * 100}%,
      #39b8a5 ${(succeeded / chartTotal) * 100}% ${((succeeded + queued) / chartTotal) * 100}%,
      #f0b45b ${((succeeded + queued) / chartTotal) * 100}% ${((succeeded + queued + running) / chartTotal) * 100}%,
      #f07883 ${((succeeded + queued + running + failed + deadLetter) / chartTotal) * 100}% 100%
    )`,
  }

  function formatDate(date) {
    if (!date) return '—'
    return new Date(date).toLocaleString()
  }

  function statusClass(status) {
    return (status || 'unknown').toLowerCase().replaceAll('_', '-')
  }

  const stats = [
    { label: 'Total jobs', value: total, icon: '▦', tone: 'purple', note: 'All recorded jobs' },
    { label: 'Queued', value: queued, icon: '◷', tone: 'blue', note: 'Waiting for a worker' },
    { label: 'Running', value: running, icon: '↗', tone: 'cyan', note: 'Currently processing' },
    { label: 'Succeeded', value: succeeded, icon: '✓', tone: 'green', note: 'Completed successfully' },
    { label: 'Failed', value: failed, icon: '!', tone: 'orange', note: 'Failed executions' },
    { label: 'Dead letter', value: deadLetter, icon: '⊘', tone: 'red', note: 'Reached retry limit' },
  ]

  return (
    <div className="dashboard-shell">
      <aside className="sidebar">
        <a className="brand" href="#overview">
          <span className="brand-mark">L</span>
          <span>ledger<span className="brand-period">.</span></span>
        </a>

        <div className="sidebar-caption">WORKSPACE</div>
        <nav className="sidebar-nav">
          <a className="nav-item active" href="#overview"><span>◫</span> Overview</a>
          <a className="nav-item" href="#jobs"><span>▤</span> Jobs <span className="nav-count">{total}</span></a>
          <a className="nav-item" href="#activity"><span>◷</span> Activity</a>
        </nav>

        <div className="sidebar-caption system-caption">SYSTEM</div>
        <div className="sidebar-info">
          <div className="sidebar-info-icon">⌘</div>
          <div>
            <strong>Distributed queue</strong>
            <small>Task management</small>
          </div>
        </div>

        <div className="sidebar-bottom">
          <div className="sidebar-avatar">L</div>
          <div className="sidebar-user">
            <strong>Ledger Admin</strong>
            <small>Workspace</small>
          </div>
          <span className="more-dots">···</span>
        </div>
      </aside>

      <main className="main-panel">
        <header className="topbar">
          <div className="breadcrumb">Workspace <span>/</span> Overview</div>
          <div className="topbar-right">
            <div className={`connection-pill ${error ? 'offline' : ''}`}>
              <span className="connection-dot" />
              {error ? 'Connection issue' : 'API connection'}
            </div>
            <button className="icon-button" onClick={fetchJobs} title="Refresh data">↻</button>
            <div className="topbar-avatar">LA</div>
          </div>
        </header>

        <div className="page-content" id="overview">
          <section className="welcome-row">
            <div>
              <div className="eyebrow">CONTROL CENTER</div>
              <h1>Dashboard overview</h1>
              <p className="page-subtitle">Monitor your distributed jobs and system activity in one place.</p>
            </div>
            <button className="primary-button" onClick={() => {
              setShowForm(!showForm)
              setMessage('')
            }}>
              <span>＋</span> {showForm ? 'Close form' : 'Create new job'}
            </button>
          </section>

          {error && <div className="alert alert-error">⚠ {error}</div>}
          {message && <div className="alert alert-success">✓ {message}</div>}

          <section className="stats-grid">
            {stats.map((stat) => (
              <article className="stat-card" key={stat.label}>
                <div className="stat-topline">
                  <span>{stat.label}</span>
                  <span className={`stat-icon ${stat.tone}`}>{stat.icon}</span>
                </div>
                <div className="stat-value">{loading ? '—' : stat.value.toLocaleString()}</div>
                <div className="stat-note">{stat.note}</div>
              </article>
            ))}
          </section>

          <section className="overview-grid">
            <article className="panel chart-panel">
              <div className="panel-heading">
                <div>
                  <h2>Job distribution</h2>
                  <p>Current status across all recorded jobs</p>
                </div>
                <span className="panel-menu">···</span>
              </div>
              <div className="chart-content">
                <div className="donut-wrap">
                  <div className="donut-chart" style={chartStyle}>
                    <div className="donut-hole">
                      <strong>{loading ? '—' : total}</strong>
                      <span>Total jobs</span>
                    </div>
                  </div>
                </div>
                <div className="chart-legend">
                  <div><i className="legend-dot purple-dot" /><span>Succeeded</span><strong>{succeeded}</strong></div>
                  <div><i className="legend-dot blue-dot" /><span>Queued</span><strong>{queued}</strong></div>
                  <div><i className="legend-dot cyan-dot" /><span>Running</span><strong>{running}</strong></div>
                  <div><i className="legend-dot orange-dot" /><span>Failed / Dead letter</span><strong>{failed + deadLetter}</strong></div>
                </div>
              </div>
            </article>

            <article className="panel health-panel">
              <div className="panel-heading">
                <div>
                  <h2>Execution summary</h2>
                  <p>Job completion overview</p>
                </div>
                <span className="summary-symbol">↗</span>
              </div>
              <div className="success-rate">
                <strong>{loading ? '—' : `${successRate}%`}</strong>
                <span>Success rate</span>
              </div>
              <div className="progress-track">
                <div className="progress-fill" style={{ width: `${successRate}%` }} />
              </div>
              <div className="summary-breakdown">
                <div><span>Successful jobs</span><strong>{succeeded}</strong></div>
                <div><span>Retrying jobs</span><strong>{retrying}</strong></div>
                <div><span>Dead-letter jobs</span><strong>{deadLetter}</strong></div>
              </div>
            </article>
          </section>

          {showForm && (
            <section className="panel form-panel">
              <div className="panel-heading">
                <div>
                  <h2>Create a new job</h2>
                  <p>Submit a task to the Ledger job queue</p>
                </div>
                <button className="quiet-button" onClick={() => setShowForm(false)}>✕</button>
              </div>
              <form className="job-form" onSubmit={submitJob}>
                <label htmlFor="job-name">Job name</label>
                <input id="job-name" value={jobName} onChange={e => setJobName(e.target.value)} placeholder="e.g. Send welcome email" required />
                <label htmlFor="job-payload">Payload <span>JSON format</span></label>
                <textarea id="job-payload" value={payload} onChange={e => setPayload(e.target.value)} rows="4" required />
                <button className="primary-button" type="submit" disabled={submitting}>
                  {submitting ? 'Submitting…' : 'Submit job →'}
                </button>
              </form>
            </section>
          )}

          <section className="panel jobs-panel" id="jobs">
            <div className="panel-heading jobs-heading">
              <div>
                <h2>Recent jobs</h2>
                <p>Your latest task executions from the Ledger database</p>
              </div>
              <button className="secondary-button" onClick={fetchJobs}>↻ Refresh</button>
            </div>

            <div className="table-toolbar">
              <div className="search-box">
                <span>⌕</span>
                <input value={search} onChange={e => setSearch(e.target.value)} placeholder="Search jobs by name or ID..." />
              </div>
              <select value={statusFilter} onChange={e => setStatusFilter(e.target.value)} aria-label="Filter jobs by status">
                <option value="ALL">All statuses</option>
                <option value="QUEUED">Queued</option>
                <option value="RUNNING">Running</option>
                <option value="SUCCEEDED">Succeeded</option>
                <option value="FAILED">Failed</option>
                <option value="RETRYING">Retrying</option>
                <option value="DEAD_LETTER">Dead letter</option>
              </select>
            </div>

            {loading ? <div className="empty-state">Loading your jobs…</div> : (
              <div className="table-scroll">
                <table className="jobs-table">
                  <thead>
                    <tr>
                      <th>JOB NAME</th>
                      <th>JOB ID</th>
                      <th>STATUS</th>
                      <th>CREATED</th>
                      <th></th>
                    </tr>
                  </thead>
                  <tbody>
                    {filteredJobs.map(job => (
                      <tr key={job.job_id}>
                        <td>
                          <div className="job-name-cell">
                            <span className="job-file-icon">▤</span>
                            <strong>{job.job_name}</strong>
                          </div>
                        </td>
                        <td><span className="job-id">{job.job_id.slice(0, 8)}…</span></td>
                        <td><span className={`status-badge ${statusClass(job.status)}`}><i />{job.status}</span></td>
                        <td className="date-cell">{formatDate(job.created_at)}</td>
                        <td><button className="view-button" onClick={() => fetchAttempts(job)}>Details ↗</button></td>
                      </tr>
                    ))}
                    {filteredJobs.length === 0 && (
                      <tr><td colSpan="5" className="empty-state">{jobs.length ? 'No jobs match your search.' : 'No jobs found yet.'}</td></tr>
                    )}
                  </tbody>
                </table>
              </div>
            )}
            <div className="table-footer">
              <span>Showing <strong>{filteredJobs.length}</strong> of <strong>{total}</strong> jobs</span>
              <span className="auto-refresh"><i /> Auto-refreshes every 10 seconds</span>
            </div>
          </section>

          {selectedJob && (
            <section className="panel details-panel" id="activity">
              <div className="panel-heading">
                <div>
                  <h2>Job details</h2>
                  <p>{selectedJob.job_name}</p>
                </div>
                <button className="quiet-button" onClick={() => {
                  setSelectedJob(null)
                  setAttempts([])
                }}>✕</button>
              </div>
              <div className="details-grid">
                <div><span>Job ID</span><strong className="detail-id">{selectedJob.job_id}</strong></div>
                <div><span>Status</span><strong><span className={`status-badge ${statusClass(selectedJob.status)}`}><i />{selectedJob.status}</span></strong></div>
                <div><span>Created at</span><strong>{formatDate(selectedJob.created_at)}</strong></div>
                <div className="payload-details"><span>Payload</span><pre>{JSON.stringify(selectedJob.payload, null, 2)}</pre></div>
              </div>
              <div className="attempt-history">
                <h3>Attempt history</h3>
                <p>Execution and retry records for this job</p>
                {attemptsLoading ? <div className="empty-state">Loading attempts…</div> :
                  attempts.length === 0 ? <div className="empty-state">No attempt records found.</div> : (
                    <div className="table-scroll">
                      <table className="jobs-table">
                        <thead><tr><th>ATTEMPT</th><th>STATUS</th><th>WORKER ID</th><th>STARTED</th><th>FINISHED</th></tr></thead>
                        <tbody>
                          {attempts.map(attempt => (
                            <tr key={attempt.attempt_id}>
                              <td>#{attempt.attempt_number}</td>
                              <td><span className={`status-badge ${statusClass(attempt.status)}`}><i />{attempt.status}</span></td>
                              <td>{attempt.worker_id ?? '—'}</td>
                              <td className="date-cell">{formatDate(attempt.started_at)}</td>
                              <td className="date-cell">{formatDate(attempt.finished_at)}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  )}
              </div>
            </section>
          )}

          <footer className="page-footer">
            <span>LEDGER <b>•</b> DISTRIBUTED TASK MANAGEMENT</span>
            <span>{lastUpdated ? `Last updated ${lastUpdated.toLocaleTimeString()}` : 'Waiting for data'}</span>
          </footer>
        </div>
      </main>
    </div>
  )
}

export default App
