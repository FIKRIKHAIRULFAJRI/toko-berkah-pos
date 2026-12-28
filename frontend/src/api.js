export class ApiError extends Error {
  constructor(response, problem) {
    super(problem?.detail || `Layanan tidak dapat menyelesaikan permintaan (HTTP ${response.status}).`)
    this.status = response.status
    this.code = problem?.code
    this.fields = problem?.errors ?? []
    this.context = problem?.context
    this.requestId = problem?.request_id || response.headers.get('X-Request-Id')
  }
}

export async function api(path, { method = 'GET', body, csrf, signal, page = false, requestKey, download } = {}) {
  const headers = { Accept: download ? `${download}, application/problem+json` : 'application/json' }
  const binary = body instanceof Blob
  if (body !== undefined) headers['Content-Type'] = binary ? body.type : 'application/json'
  if (csrf) headers['X-CSRF-Token'] = csrf
  if (requestKey) headers['Idempotency-Key'] = requestKey

  const response = await fetch(`/api/v1${path}`, {
    method,
    headers,
    body: binary ? body : JSON.stringify(body),
    credentials: 'same-origin',
    signal,
  })
  const contentType = response.headers.get('Content-Type')?.split(';')[0].trim().toLowerCase()
  if (!response.ok) {
    const problem = contentType === 'application/problem+json'
      ? await response.json()
      : null
    throw new ApiError(response, problem)
  }
  if (download) {
    if (contentType !== download || response.status === 204) {
      throw new ApiError(response, { detail: 'Layanan tidak mengirim file dalam format yang diminta.' })
    }
    const blob = await response.blob()
    if (!blob.size) throw new ApiError(response, { detail: 'File yang diterima kosong.' })
    return { blob, disposition: response.headers.get('Content-Disposition') }
  }
  if (response.status === 204) return
  const payload = await response.json()
  return page ? payload : payload.data
}

export function errorMessage(error) {
  if (!(error instanceof ApiError)) return 'Tidak dapat terhubung ke layanan. Coba lagi.'
  return error.requestId ? `${error.message} (ID: ${error.requestId})` : error.message
}
