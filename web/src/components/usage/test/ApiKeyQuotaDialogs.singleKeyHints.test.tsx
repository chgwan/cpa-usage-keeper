// @vitest-environment happy-dom

// 单 key 管理面板直出三周期限额编辑器：打开即展示日/周/月当前限额（baseValue）、
// 用量、临时调整徽章，以及行内 Adjust / Clear temp / Reset 操作。

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { CpaApiKeySettingsItem } from '@/lib/types'
import { ApiKeyQuotaSection } from '../ApiKeyQuotaDialogs'

globalThis.IS_REACT_ACT_ENVIRONMENT = true

const translations: Record<string, string> = {
  'common.save': 'Save',
  'common.cancel': 'Cancel',
  'usage_stats.api_key_quota_settings_hint_single_key': 'SINGLE_KEY_NORMAL_HINT',
  'usage_stats.api_key_quota_adjustment_hint_single_key': 'SINGLE_KEY_TEMP_HINT',
  'usage_stats.api_key_policy_limit_cost': 'Cost (USD)',
  'usage_stats.api_key_policy_window_daily': 'Daily',
  'usage_stats.api_key_policy_window_weekly': 'Weekly',
  'usage_stats.api_key_policy_window_monthly': 'Monthly',
  'usage_stats.api_key_quota_no_limit_placeholder': 'No limit',
  'usage_stats.api_key_quota_adjustment_amount_label': 'Adjustment amount (USD)',
  'usage_stats.api_key_quota_adjustment_apply': 'Apply adjustment',
  'usage_stats.api_key_quota_adjustment_invalid_value': 'Invalid adjustment',
  'usage_stats.api_key_quota_adjustment_badge': 'temp {{amount}}',
  'usage_stats.api_key_quota_adjustment_title': 'Normal limit: {{value}}',
  'usage_stats.api_key_quota_row_adjust': 'Adjust',
  'usage_stats.api_key_quota_row_clear_temp': 'Clear temp',
  'usage_stats.api_key_quota_reset_submit': 'Reset',
  'usage_stats.api_key_quota_reset_hint': 'Reset hint',
  'usage_stats.api_key_policy_invalid_value': 'Invalid limit',
  'usage_stats.api_key_policy_logs': 'Logs',
}

const t = (key: string, options?: Record<string, string>) => {
  const template = translations[key] ?? key
  if (!options) return template
  return template.replace(/\{\{(\w+)\}\}/g, (_, name: string) => String(options[name] ?? ''))
}

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t }),
}))

const item: CpaApiKeySettingsItem = {
  id: '42',
  sourceType: 'native',
  accessProvider: '',
  apiKey: 'sk-single123456',
  keyAlias: 'Single',
  displayKey: 'sk-*********123456',
  label: 'Single',
  lastSyncedAt: '2026-05-13T00:00:00Z',
  policy: {
    enabled: true,
    enforcementState: 'active',
    tightest: null,
    limits: [
      { type: 'cost', window: 'weekly', value: 600, used: 40, ratio: 40 / 600, baseValue: 100, adjustmentUsd: 500 },
    ],
  },
}

const setInputValue = (input: HTMLInputElement, value: string) => {
  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

describe('ApiKeyQuotaSection direct 3-window editor', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
  })

  it('shows all 3 windows immediately on open with baseValue pre-filled and temp badge visible', () => {
    act(() => {
      root.render(
        <ApiKeyQuotaSection
          item={item}
          onSubmit={vi.fn(async () => true)}
          onAdjust={vi.fn(async () => null)}
          onClearAdjustments={vi.fn(async () => true)}
          onResetQuotas={vi.fn(async () => true)}
        />,
      )
    })

    expect(container.textContent).toContain('SINGLE_KEY_NORMAL_HINT')
    // 不再有批量模式切换与周期复选框。
    expect(container.querySelector('[data-api-key-quota-mode]')).toBeNull()
    expect(container.querySelector('[data-api-key-quota-period]')).toBeNull()

    const dailyInput = container.querySelector<HTMLInputElement>('input[data-api-key-quota-value="daily"]')!
    const weeklyInput = container.querySelector<HTMLInputElement>('input[data-api-key-quota-value="weekly"]')!
    const monthlyInput = container.querySelector<HTMLInputElement>('input[data-api-key-quota-value="monthly"]')!
    expect(dailyInput.value).toBe('')
    // 必须预填常规限额 100，而不是临时调整后的生效值 600。
    expect(weeklyInput.value).toBe('100')
    expect(monthlyInput.value).toBe('')

    expect(container.querySelector('[data-api-key-quota-row-status="daily"]')?.textContent).toBe('No limit')
    expect(container.querySelector('[data-api-key-quota-row-status="weekly"]')?.textContent).toContain('$40.0000 / $600.0000 · 7%')
    expect(container.querySelector('[data-api-key-quota-current-adjustment="weekly"]')?.textContent).toContain('temp +$500.00')

    // 未配置限额的周期不显示 Adjust / Clear temp / Reset。
    expect(container.querySelector('[data-api-key-quota-row-adjust="daily"]')).toBeNull()
    expect(container.querySelector('[data-api-key-quota-row-clear="daily"]')).toBeNull()
    expect(container.querySelector('[data-api-key-quota-row-reset="daily"]')).toBeNull()
    expect(container.querySelector('[data-api-key-quota-row-adjust="weekly"]')).not.toBeNull()
    expect(container.querySelector('[data-api-key-quota-row-clear="weekly"]')).not.toBeNull()
    expect(container.querySelector('[data-api-key-quota-row-reset="weekly"]')).not.toBeNull()
  })

  it('validates and saves all 3 windows directly (treating empty as null removal)', async () => {
    const onSubmit = vi.fn(async () => true)
    act(() => {
      root.render(<ApiKeyQuotaSection item={item} onSubmit={onSubmit} />)
    })

    const dailyInput = container.querySelector<HTMLInputElement>('input[data-api-key-quota-value="daily"]')!
    const weeklyInput = container.querySelector<HTMLInputElement>('input[data-api-key-quota-value="weekly"]')!
    const submit = container.querySelector<HTMLButtonElement>('[data-api-key-quota-settings-submit]')!

    // 0 或负数被拦截，不发起请求。
    await act(async () => { setInputValue(dailyInput, '0') })
    await act(async () => { submit.click(); await Promise.resolve() })
    expect(onSubmit).not.toHaveBeenCalled()
    expect(container.textContent).toContain('Invalid limit')

    await act(async () => {
      setInputValue(dailyInput, '25')
      setInputValue(weeklyInput, '')
    })
    await act(async () => { submit.click(); await Promise.resolve() })
    expect(onSubmit).toHaveBeenCalledWith({
      apiKeyIds: ['42'],
      limits: { daily: 25, weekly: null, monthly: null },
    })
  })

  it('supports inline per-window Adjust, Clear temp, and single-key Reset without checkboxes', async () => {
    const onAdjust = vi.fn(async () => ({ applied: [{ apiKeyId: '42', window: 'weekly' as const }], skipped: [] }))
    const onClearAdjustments = vi.fn(async () => true)
    const onResetQuotas = vi.fn(async () => true)

    act(() => {
      root.render(
        <ApiKeyQuotaSection
          item={item}
          onSubmit={vi.fn(async () => true)}
          onAdjust={onAdjust}
          onClearAdjustments={onClearAdjustments}
          onResetQuotas={onResetQuotas}
        />,
      )
    })

    // 展开行内临时调整。
    act(() => {
      container.querySelector<HTMLButtonElement>('[data-api-key-quota-row-adjust="weekly"]')!.click()
    })
    expect(container.querySelector('[data-api-key-quota-row-adjust-bar="weekly"]')?.textContent).toContain('SINGLE_KEY_TEMP_HINT')

    // 无效金额报错。
    await act(async () => {
      container.querySelector<HTMLButtonElement>('[data-api-key-quota-adjustment-apply]')!.click()
      await Promise.resolve()
    })
    expect(onAdjust).not.toHaveBeenCalled()
    expect(container.textContent).toContain('Invalid adjustment')

    // 应用有效金额后收起调整栏。
    const amountInput = container.querySelector<HTMLInputElement>('[data-api-key-quota-adjustment-amount]')!
    await act(async () => { setInputValue(amountInput, '+200') })
    await act(async () => {
      container.querySelector<HTMLButtonElement>('[data-api-key-quota-adjustment-apply]')!.click()
      await Promise.resolve()
    })
    expect(onAdjust).toHaveBeenCalledWith({ apiKeyIds: ['42'], windows: ['weekly'], deltaUsd: 200 })
    expect(container.querySelector('[data-api-key-quota-row-adjust-bar="weekly"]')).toBeNull()

    // 清除临时调整。
    await act(async () => {
      container.querySelector<HTMLButtonElement>('[data-api-key-quota-row-clear="weekly"]')!.click()
      await Promise.resolve()
    })
    expect(onClearAdjustments).toHaveBeenCalledWith({ apiKeyIds: ['42'], windows: ['weekly'] })

    // 单周期清零：固定 allKeys: false。
    await act(async () => {
      container.querySelector<HTMLButtonElement>('[data-api-key-quota-row-reset="weekly"]')!.click()
      await Promise.resolve()
    })
    expect(onResetQuotas).toHaveBeenCalledWith({ allKeys: false, apiKeyIds: ['42'], windows: ['weekly'] })
  })

  it('preserves unsaved user edits during background item refreshes, and syncs clean windows or new items', () => {
    act(() => {
      root.render(<ApiKeyQuotaSection item={item} onSubmit={vi.fn(async () => true)} />)
    })

    const dailyInput = () => container.querySelector<HTMLInputElement>('input[data-api-key-quota-value="daily"]')!
    const weeklyInput = () => container.querySelector<HTMLInputElement>('input[data-api-key-quota-value="weekly"]')!

    // 用户把 daily 改成未保存的 77；weekly 未动。
    act(() => { setInputValue(dailyInput(), '77') })

    // 后台刷新更新了 weekly 限额，未保存的 daily 77 必须保留。
    const refreshed: CpaApiKeySettingsItem = {
      ...item,
      policy: {
        ...item.policy!,
        limits: [{ type: 'cost', window: 'weekly', value: 250, used: 40, ratio: 40 / 250, baseValue: 250 }],
      },
    }
    act(() => {
      root.render(<ApiKeyQuotaSection item={refreshed} onSubmit={vi.fn(async () => true)} />)
    })
    expect(dailyInput().value).toBe('77')
    expect(weeklyInput().value).toBe('250')

    // 切换到另一个 key 时重置全部草稿。
    const otherItem: CpaApiKeySettingsItem = { ...item, id: '99', policy: { enabled: true, enforcementState: 'active', tightest: null, limits: [] } }
    act(() => {
      root.render(<ApiKeyQuotaSection item={otherItem} onSubmit={vi.fn(async () => true)} />)
    })
    expect(dailyInput().value).toBe('')
    expect(weeklyInput().value).toBe('')
  })
})
