import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, waitFor } from '@testing-library/react'
import { ProxyTab } from './ProxyTab'
import { DEFAULT_GITHUB_PREFIXES } from '../proxy/proxySchema'

const testGitHubProxies = vi.hoisted(() => vi.fn())

// The real service talks to the Wails runtime, which does not exist in jsdom.
vi.mock('../../services/registryApi', () => ({
  registryApi: { testGitHubProxies },
}))

beforeEach(() => {
  testGitHubProxies.mockReset()
})

// Radix (indirect dependency of @rjsf/shadcn) reads ResizeObserver in a layout effect.
class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
;(globalThis as any).ResizeObserver = (globalThis as any).ResizeObserver || ResizeObserverStub

/** ShadowFormHost renders into a shadow root, which testing-library queries do not pierce. */
function shadowRootOf(container: HTMLElement): ShadowRoot | null {
  const host = Array.from(container.querySelectorAll('div')).find((el) => el.shadowRoot)
  return host?.shadowRoot ?? null
}

describe('Plugins Manager ProxyTab', () => {
  it('renders the proxy form inside the shadow root', async () => {
    const { container } = render(<ProxyTab />)
    await waitFor(() => {
      expect(shadowRootOf(container)?.textContent).toContain('settings.fields.proxy_mode')
    })
  })

  it('edits and deletes prefixes without replacing the whole form data', async () => {
    const { container } = render(<ProxyTab />)
    const shadow = await waitFor(() => {
      const root = shadowRootOf(container)
      expect(root?.textContent).toContain('settings.fields.proxy_mode')
      return root as ShadowRoot
    })

    const githubOption = Array.from(shadow.querySelectorAll('button')).find(
      (button) => button.textContent === 'proxy.mode.github',
    )
    expect(githubOption).toBeTruthy()
    fireEvent.click(githubOption as HTMLButtonElement)

    const inputs = () => shadowRootOf(container)?.querySelectorAll('input') ?? []
    await waitFor(() => {
      expect(shadowRootOf(container)?.textContent).toContain('settings.fields.github_prefixes')
      // Three default prefixes plus the add-prefix input.
      expect(inputs()).toHaveLength(4)
    })

    // Reordering through the arrow buttons exercises the same update path as drag and drop.
    const values = () =>
      Array.from(inputs())
        .slice(0, 3)
        .map((input) => (input as HTMLInputElement).value)
    const moveDown = shadowRootOf(container)?.querySelector(
      'button[aria-label="proxy.prefix.move_down"]',
    ) as HTMLButtonElement | null
    fireEvent.click(moveDown as HTMLButtonElement)
    await waitFor(() => {
      expect(values()).toEqual([
        DEFAULT_GITHUB_PREFIXES[1],
        DEFAULT_GITHUB_PREFIXES[0],
        DEFAULT_GITHUB_PREFIXES[2],
      ])
    })

    // Native HTML5 drag and drop: drag the first row onto the second one to restore the order.
    const rows = () =>
      Array.from(inputs())
        .slice(0, 3)
        .map((input) => input.parentElement as HTMLElement)
    const dataTransfer = {
      effectAllowed: '',
      dropEffect: '',
      // The Wails runtime has a global dragover listener that reads types.includes('Files').
      types: [] as string[],
      setData: () => {},
      getData: () => '',
    }
    fireEvent.dragStart(rows()[0], { dataTransfer })
    fireEvent.dragOver(rows()[1], { dataTransfer, clientY: 0 })
    fireEvent.drop(rows()[1], { dataTransfer, clientY: 0 })
    await waitFor(() => {
      expect(values()).toEqual([...DEFAULT_GITHUB_PREFIXES])
    })

    // Editing a row keeps the rest of the list (the old bug replaced the whole form data with the
    // array, which wiped every other field and eventually the form).
    fireEvent.change(inputs()[0], { target: { value: 'https://edited.example/' } })
    await waitFor(() => {
      expect((inputs()[0] as HTMLInputElement).value).toBe('https://edited.example/')
      expect(inputs()).toHaveLength(4)
    })

    // Deleting removes exactly one row.
    const removeButton = () =>
      shadowRootOf(container)?.querySelector(
        'button[aria-label="proxy.prefix.remove"]',
      ) as HTMLButtonElement | null
    fireEvent.click(removeButton() as HTMLButtonElement)
    await waitFor(() => expect(inputs()).toHaveLength(3))
    fireEvent.click(removeButton() as HTMLButtonElement)
    await waitFor(() => expect(inputs()).toHaveLength(2))

    // Removing every prefix keeps the form alive (only the add-prefix input remains).
    fireEvent.click(removeButton() as HTMLButtonElement)
    await waitFor(() => {
      expect(inputs()).toHaveLength(1)
      expect(shadowRootOf(container)?.textContent).toContain('settings.fields.proxy_mode')
    })

    // Adding a prefix brings the list back.
    const draft = inputs()[0]
    fireEvent.change(draft, { target: { value: 'https://new.example' } })
    const addButton = Array.from(shadowRootOf(container)?.querySelectorAll('button') ?? []).find(
      (button) => button.getAttribute('aria-label') === 'proxy.prefix.add',
    ) as HTMLButtonElement
    fireEvent.click(addButton)
    await waitFor(() => expect(inputs()).toHaveLength(2))
  })

  async function openGitHubForm(container: HTMLElement): Promise<ShadowRoot> {
    const shadow = await waitFor(() => {
      const root = shadowRootOf(container)
      expect(root?.textContent).toContain('settings.fields.proxy_mode')
      return root as ShadowRoot
    })
    const option = Array.from(shadow.querySelectorAll('button')).find(
      (button) => button.textContent === 'proxy.mode.github',
    )
    fireEvent.click(option as HTMLButtonElement)
    await waitFor(() => {
      expect(shadowRootOf(container)?.textContent).toContain('settings.fields.github_prefixes')
    })
    return shadowRootOf(container) as ShadowRoot
  }

  it('tests every prefix and shows the latency of each', async () => {
    testGitHubProxies.mockImplementation(async (prefixes: string[]) => {
      const prefix = prefixes[0]
      return DEFAULT_GITHUB_PREFIXES.indexOf(prefix) === 1
        ? [{ prefix, ok: false, status: 502, latencyMs: 210, error: 'HTTP 502 Bad Gateway' }]
        : [{ prefix, ok: true, status: 200, latencyMs: 120 }]
    })

    const { container } = render(<ProxyTab />)
    const shadow = await openGitHubForm(container)
    const testAll = Array.from(shadow.querySelectorAll('button')).find(
      (button) => button.getAttribute('aria-label') === 'proxy.prefix.test_all',
    ) as HTMLButtonElement | undefined
    expect(testAll).toBeTruthy()
    fireEvent.click(testAll as HTMLButtonElement)

    await waitFor(() => {
      // Sequential, one request per prefix, in list order.
      expect(testGitHubProxies.mock.calls.map((call) => call[0][0])).toEqual([
        ...DEFAULT_GITHUB_PREFIXES,
      ])
      const text = shadowRootOf(container)?.textContent ?? ''
      expect(text).toContain('120 ms')
      expect(text).toContain('proxy.prefix.failed')
    })
  })

  it('tests a single prefix from its row', async () => {
    testGitHubProxies.mockResolvedValue([
      { prefix: DEFAULT_GITHUB_PREFIXES[0], ok: true, status: 200, latencyMs: 88 },
    ])

    const { container } = render(<ProxyTab />)
    const shadow = await openGitHubForm(container)
    const rowTest = shadow.querySelector(
      'button[aria-label="proxy.prefix.test"]',
    ) as HTMLButtonElement | null
    expect(rowTest).toBeTruthy()
    fireEvent.click(rowTest as HTMLButtonElement)

    await waitFor(() => {
      expect(testGitHubProxies).toHaveBeenCalledWith([DEFAULT_GITHUB_PREFIXES[0]])
      expect(shadowRootOf(container)?.textContent).toContain('88 ms')
    })
  })
})
