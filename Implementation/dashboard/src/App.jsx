
import { useEffect, useState } from 'react'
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

  async function fetchJobs() {
    try {
      const response = await fetch('/api/jobs')
      if (!response.ok) throw new Error('Could not load jobs')
      const data = await response.json()
      setJobs(data)
      setError('')
    } catch (err) {
      setError(err.message)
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
      setAttempts(data)
    } catch (err) {
      setError(err.message)
    } finally {
      setAttemptsLoading(false)
    }
  }

  async function submitJob(e) {
    e.preventDefault()
    setSubmitting(true)
    setMessage('')
    setError('')

    try {
      const parsedPayload = JSON.parse(payload)

      const response = await fetch('/api/jobs', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          job_name: jobName,
          payload: parsedPayload
        })
      })

      const result = await response.json()

      if (!response.ok) {
        throw new Error(result.error || 'Job submission failed')
      }

      setMessage('Job submitted successfully!')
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

  const totalJobs = jobs.length
  const queuedJobs = jobs.filter(job => job.status === 'QUEUED').length
  const runningJobs = jobs.filter(job => job.status === 'RUNNING').length
  const succeededJobs = jobs.filter(job => job.status === 'SUCCEEDED').length
  const failedJobs = jobs.filter(
    job => job.status === 'FAILED' || job.status === 'DEAD_LETTER'
  ).length

  function formatDate(date) {
    if (!date) return 'Not available'
    return new Date(date).toLocaleString()
  }

  return (
    <div className="dashboard">
      <aside className="sidebar">
        <div className="logo">Ledger<span>.</span></div>
        <p className="sidebar-label">MAIN MENU</p>
        <nav>
          <a className="nav-link active" href="#overview">Overview</a>
          <a className="nav-link" href="#jobs">Jobs</a>
          <a className="nav-link" href="#jobs">Schedules</a>
          <a className="nav-link" href="#jobs">Queues</a>
          <a className="nav-link" href="#jobs">Workers</a>
        </nav>
        <div className="sidebar-footer">
          <p>Distributed Task System</p>
          <small>Admin Dashboard</small>
        </div>
      </aside>

      <main className="main-content">
        <header className="topbar">
          <div>
            <h1>Dashboard Overview</h1>
            <p>Monitor and manage your background jobs.</p>
          </div>
          <div className="system-status">
            <span className="status-dot"></span>
            System connected
          </div>
        </header>

        {error && <div className="error-message">{error}</div>}
        {message && <div className="success-message">{message}</div>}

        <section className="stats-grid" id="overview">
          <div className="stat-card"><p>Total Jobs</p><h2>{totalJobs}</h2></div>
          <div className="stat-card"><p>Queued Jobs</p><h2>{queuedJobs}</h2></div>
          <div className="stat-card"><p>Running Jobs</p><h2>{runningJobs}</h2></div>
          <div className="stat-card"><p>Successful Jobs</p><h2>{succeededJobs}</h2></div>
          <div className="stat-card"><p>Failed Jobs</p><h2>{failedJobs}</h2></div>
        </section>

        <section className="content-card" id="jobs">
          <div className="section-heading">
            <div>
              <h2>Recent Jobs</h2>
              <p>Live job records from your Ledger database</p>
            </div>
            <div>
              <button onClick={fetchJobs}>Refresh</button>
              {' '}
              <button onClick={() => {
                setShowForm(!showForm)
                setMessage('')
              }}>
                {showForm ? 'Cancel' : '+ Submit New Job'}
              </button>
            </div>
          </div>

          {showForm && (
            <form className="job-form" onSubmit={submitJob}>
              <h3>Submit a New Job</h3>
              <label>Job Name</label>
              <input
                type="text"
                value={jobName}
                onChange={e => setJobName(e.target.value)}
                placeholder="Enter job name"
                required
              />

              <label>Payload (JSON)</label>
              <textarea
                value={payload}
                onChange={e => setPayload(e.target.value)}
                rows="4"
                required
              />

              <button type="submit" disabled={submitting}>
                {submitting ? 'Submitting...' : 'Submit Job'}
              </button>
            </form>
          )}

          {loading ? <p className="loading-message">Loading jobs...</p> : (
            <div className="table-container">
              <table>
                <thead>
                  <tr>
                    <th>Job Name</th>
                    <th>Job ID</th>
                    <th>Status</th>
                    <th>Created At</th>
                    <th>Details</th>
                  </tr>
                </thead>
                <tbody>
                  {jobs.map(job => (
                    <tr key={job.job_id}>
                      <td>{job.job_name}</td>
                      <td className="job-id">{job.job_id.slice(0, 8)}...</td>
                      <td>
                        <span className={`status-badge ${job.status.toLowerCase()}`}>
                          {job.status}
                        </span>
                      </td>
                      <td>{formatDate(job.created_at)}</td>
                      <td><button onClick={() => fetchAttempts(job)}>View</button></td>
                    </tr>
                  ))}
                  {jobs.length === 0 && (
                    <tr><td colSpan="5">No jobs found.</td></tr>
                  )}
                </tbody>
              </table>
            </div>
          )}
        </section>

        {selectedJob && (
          <section className="content-card job-details">
            <div className="section-heading">
              <div>
                <h2>Job Details</h2>
                <p>{selectedJob.job_name}</p>
              </div>
              <button onClick={() => {
                setSelectedJob(null)
                setAttempts([])
              }}>Close</button>
            </div>

            <div className="details-grid">
              <div><small>Job ID</small><strong>{selectedJob.job_id}</strong></div>
              <div><small>Status</small><strong>{selectedJob.status}</strong></div>
              <div><small>Created At</small><strong>{formatDate(selectedJob.created_at)}</strong></div>
              <div className="payload-details">
                <small>Payload</small>
                <pre>{JSON.stringify(selectedJob.payload, null, 2)}</pre>
              </div>
            </div>

            <div className="attempt-history">
              <h3>Job Attempt History</h3>
              <p>Execution and retry records for this job.</p>

              {attemptsLoading ? <p>Loading attempts...</p> :
                attempts.length === 0 ? <p>No attempt records found for this job.</p> : (
                  <div className="table-container">
                    <table>
                      <thead>
                        <tr>
                          <th>Attempt</th>
                          <th>Status</th>
                          <th>Worker ID</th>
                          <th>Started At</th>
                          <th>Finished At</th>
                        </tr>
                      </thead>
                      <tbody>
                        {attempts.map(attempt => (
                          <tr key={attempt.attempt_id}>
                            <td>{attempt.attempt_number}</td>
                            <td>
                              <span className={`status-badge ${attempt.status.toLowerCase()}`}>
                                {attempt.status}
                              </span>
                            </td>
                            <td>{attempt.worker_id ?? 'Not assigned'}</td>
                            <td>{formatDate(attempt.started_at)}</td>
                            <td>{formatDate(attempt.finished_at)}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
            </div>
          </section>
        )}
      </main>
    </div>
  )
}

export default App
