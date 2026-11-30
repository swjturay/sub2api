import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import CPRQuotaActions from '../CPRQuotaActions.vue'

const { queryCredits, consumeCredit } = vi.hoisted(() => ({
  queryCredits: vi.fn(),
  consumeCredit: vi.fn(),
}))

vi.mock('@/api/admin/accounts', () => ({
  consumeCPRResetCredit: consumeCredit,
  queryCPRResetCredits: queryCredits,
  refreshCPRQuota: vi.fn(),
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

it('uses the same request ID after an unconfirmed reset and a remount', async () => {
  const key = 'cpr-quota-reset:42:binding'
  sessionStorage.removeItem(key)
  queryCredits.mockResolvedValueOnce({ available_count: 1, binding: 'binding' })
    .mockResolvedValueOnce({ available_count: 0, binding: 'binding' })
  consumeCredit.mockRejectedValueOnce(new Error('lost response')).mockResolvedValueOnce({ code: 'already_redeemed' })

  const mountActions = () => mount(CPRQuotaActions, {
    props: { accountId: 42 },
    global: {
      stubs: {
        ConfirmDialog: {
          props: ['show'],
          template: '<button v-if="show" data-testid="confirm-reset" @click="$emit(\'confirm\')">Confirm</button>',
        },
      },
    },
  })
  const attemptReset = async (wrapper: ReturnType<typeof mountActions>) => {
    await wrapper.findAll('button')[1].trigger('click')
    await flushPromises()
    await wrapper.findAll('button')[2].trigger('click')
    await wrapper.get('[data-testid="confirm-reset"]').trigger('click')
    await flushPromises()
  }

  const first = mountActions()
  await attemptReset(first)
  const requestID = sessionStorage.getItem(key)
  expect(requestID).toBeTruthy()
  expect(consumeCredit).toHaveBeenLastCalledWith(42, 'binding', requestID)
  expect(first.emitted('reset')).toBeUndefined()
  first.unmount()

  const second = mountActions()
  await attemptReset(second)
  expect(consumeCredit).toHaveBeenLastCalledWith(42, 'binding', requestID)
  expect(second.emitted('reset')).toHaveLength(1)
  expect(sessionStorage.getItem(key)).toBeNull()
  second.unmount()
})
