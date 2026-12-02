import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { Button } from './button'

describe('Button', () => {
  it('renders the default accent-solid variant and size', () => {
    render(<Button>Click me</Button>)

    const btn = screen.getByRole('button', { name: 'Click me' })
    expect(btn.className).toContain('bg-primary')
    expect(btn.className).toContain('text-primary-foreground')
    expect(btn.className).toContain('h-8')
  })

  it('renders the soft variant', () => {
    render(
      <Button variant="soft" size="sm">
        Soft
      </Button>,
    )

    const btn = screen.getByRole('button', { name: 'Soft' })
    expect(btn.className).toContain('bg-primary/10')
    expect(btn.className).toContain('text-primary')
    expect(btn.className).toContain('h-7')
  })

  it('renders the ghost variant with the accent hover', () => {
    render(<Button variant="ghost">Ghost</Button>)

    const btn = screen.getByRole('button', { name: 'Ghost' })
    expect(btn.className).toContain('hover:bg-primary/10')
    expect(btn.className).toContain('hover:text-primary')
  })

  it('marks a destructive trigger without adding a danger color', () => {
    render(
      <Button variant="ghost" danger>
        Delete
      </Button>,
    )

    const btn = screen.getByRole('button', { name: 'Delete' })
    expect(btn.getAttribute('data-danger')).toBe('true')
    expect(btn.className).not.toContain('text-destructive')
  })

  it('renders the icon size', () => {
    render(
      <Button size="icon" aria-label="Close">
        ×
      </Button>,
    )

    const btn = screen.getByRole('button', { name: 'Close' })
    expect(btn.className).toContain('size-7')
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

  it('exposes data-slot for density/theming hooks', () => {
    render(<Button>Hook</Button>)

    const btn = screen.getByRole('button', { name: 'Hook' })
    expect(btn.getAttribute('data-slot')).toBe('button')
  })
})
