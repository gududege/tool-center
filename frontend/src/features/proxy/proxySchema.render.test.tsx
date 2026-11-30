import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import { withTheme } from '@rjsf/core'
import { Theme as ShadcnTheme } from '@rjsf/shadcn'
import validator from '../../lib/rjsfValidator'
import { ProxyPrefixListField } from '../../components/widgets/ProxyPrefixListWidget'
import { DEFAULT_GITHUB_PREFIXES, getProxySchema, getProxyUiSchema } from './proxySchema'

// Radix reads ResizeObserver in a layout effect; jsdom does not provide it.
class ResizeObserverStub {
  observe() {}
  unobserve() {}
  disconnect() {}
}
;(globalThis as any).ResizeObserver = (globalThis as any).ResizeObserver || ResizeObserverStub

const Form = withTheme(ShadcnTheme)

// Minimal stand-in for the settings page's ChoiceChipsWidget: the real one lives in the settings
// widgets module and only matters for its look, not for the conditional fields under test.
function ChoiceChipsStub(props: any) {
  const enumOptions = props.options?.enumOptions ?? []
  return (
    <div>
      {enumOptions.map((option: any) => (
        <button key={String(option.value)} type="button" onClick={() => props.onChange(option.value)}>
          {option.label}
        </button>
      ))}
    </div>
  )
}

function renderProxy(formData: Record<string, unknown>, github = true) {
  return render(
    <Form
      schema={getProxySchema(undefined, { github })}
      uiSchema={getProxyUiSchema(undefined, { github })}
      formData={formData as any}
      validator={validator}
      widgets={{ choiceChips: ChoiceChipsStub }}
      fields={{ proxyPrefixList: ProxyPrefixListField }}
      experimental_defaultFormStateBehavior={{
        arrayMinItems: { populate: 'never' },
        emptyObjectFields: 'skipDefaults',
      }}
    />,
  )
}

describe('proxy form conditionals', () => {
  it('hides the custom and GitHub fields in no-proxy mode', () => {
    renderProxy({ mode: 'none', githubPrefixes: [...DEFAULT_GITHUB_PREFIXES] })
    expect(screen.queryByText(/Host/)).toBeNull()
    expect(screen.queryByText(/Port/)).toBeNull()
    expect(screen.queryByText(/GitHub proxy prefixes/)).toBeNull()
    expect(screen.getByText('Proxy mode')).toBeTruthy()
  })

  it('shows the custom connection fields in custom mode', () => {
    renderProxy({
      mode: 'custom',
      protocol: 'http',
      host: '127.0.0.1',
      port: 8080,
      username: '',
      password: '',
    })
    expect(screen.getByText(/Protocol/)).toBeTruthy()
    expect(screen.getByText(/Host/)).toBeTruthy()
    expect(screen.getByText(/Port/)).toBeTruthy()
    expect(screen.getByText(/Username/)).toBeTruthy()
    expect(screen.queryByText(/GitHub proxy prefixes/)).toBeNull()
  })

  it('shows the ordered prefix list in github mode', () => {
    renderProxy({ mode: 'github', githubPrefixes: [...DEFAULT_GITHUB_PREFIXES] })
    expect(screen.getByText(/GitHub proxy prefixes/)).toBeTruthy()
    // Three prefix inputs plus the add-prefix input come from the custom field.
    expect(screen.getAllByRole('textbox')).toHaveLength(DEFAULT_GITHUB_PREFIXES.length + 1)
    expect(screen.queryByText(/Host/)).toBeNull()
  })

  it('hides the GitHub branch when the form does not support it', () => {
    renderProxy({ mode: 'github', githubPrefixes: [...DEFAULT_GITHUB_PREFIXES] }, false)
    expect(screen.queryByText(/GitHub proxy prefixes/)).toBeNull()
  })
})
