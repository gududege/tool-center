import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { Button } from './button'

describe('Button', () => {
  it('renders with default variant and size (token-based)', () => {
    render(<Button>Click me</Button>)

    const btn = screen.getByRole('button', { name: 'Click me' })
    expect(btn).toBeDefined()
    // nova preset: token-based colors + compact size
    expect(btn.className).toContain('bg-primary')
    expect(btn.className).toContain('text-primary-foreground')
    expect(btn.className).toContain('h-8')
  })

  it('renders destructive variant with token styles', () => {
    render(
      <Button variant="destructive" size="sm">
        Delete
      </Button>,
    )

    const btn = screen.getByRole('button', { name: 'Delete' })
    expect(btn.className).toContain('text-destructive')
    expect(btn.className).toContain('h-7')
  })

  it('forwards native button attributes', () => {
    render(
      <Button disabled type="submit">
        Submit
      </Button>,
    )

    const btn = screen.getByRole('button', { name: 'Submit' })
    expect((btn as HTMLButtonElement).disabled).toBe(true)
    expect((btn as HTMLButtonElement).type).toBe('submit')
  })

  it('renders secondary variant with token styles', () => {
    render(<Button variant="secondary">Secondary</Button>)

    const btn = screen.getByRole('button', { name: 'Secondary' })
    expect(btn.className).toContain('bg-secondary')
    expect(btn.className).toContain('text-secondary-foreground')
  })

  it('exposes data-slot for density/theming hooks', () => {
    render(<Button>Hook</Button>)

    const btn = screen.getByRole('button', { name: 'Hook' })
    expect(btn.getAttribute('data-slot')).toBe('button')
  })
})
