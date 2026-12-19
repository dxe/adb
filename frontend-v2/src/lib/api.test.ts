import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

// ApiClient uses a "/" prefix in the browser, producing root-relative request
// URLs that a real browser resolves against the document. Under jsdom the
// global Request comes from node's undici, which rejects relative URLs, so
// shim it to resolve them against a base origin for the duration of the test.
const RealRequest = globalThis.Request
class BaseResolvingRequest extends RealRequest {
  constructor(input: RequestInfo | URL, init?: RequestInit) {
    if (typeof input === 'string' && input.startsWith('/')) {
      input = `http://localhost${input}`
    }
    super(input, init)
  }
}

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'content-type': 'application/json' },
  })
}

type FetchHandler = (req: Request) => Response | Promise<Response>

function stubFetch(handler: FetchHandler) {
  vi.stubGlobal(
    'fetch',
    vi.fn((input: RequestInfo | URL, init?: RequestInit) => {
      const req = input instanceof Request ? input : new Request(input, init)
      return handler(req)
    }),
  )
}

async function loadApi() {
  vi.resetModules()
  return import('./api')
}

beforeEach(() => {
  vi.stubGlobal('Request', BaseResolvingRequest)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

// Each test loads a fresh copy of the module (vi.resetModules) and drives the
// real ky client by stubbing globalThis.fetch.
describe('ApiClient error handling', () => {
  it('surfaces the server error message from a JSON error response', async () => {
    stubFetch(async () =>
      jsonResponse({ status: 'error', message: 'boom' }, 400),
    )

    const { apiClient, HTTPStatusError } = await loadApi()
    // ky drains the response body onto err.data; handleKyError must read the
    // message from there rather than re-reading the (consumed) response.
    await expect(apiClient.getUsers()).rejects.toMatchObject({
      constructor: HTTPStatusError,
      status: 400,
      message: 'boom',
    })
  })
})
