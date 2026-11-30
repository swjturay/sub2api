<template>
  <div class="mt-1 space-y-1">
    <div class="flex flex-wrap items-center gap-x-2 gap-y-1 text-[10px]">
      <button type="button" class="text-blue-600 hover:underline disabled:opacity-50 dark:text-blue-400" :disabled="busy" @click="refresh">
        {{ t('admin.accounts.cpr.refreshQuota') }}
      </button>
      <button type="button" class="text-blue-600 hover:underline disabled:opacity-50 dark:text-blue-400" :disabled="busy" @click="queryCredits">
        {{ t('admin.accounts.cpr.queryResetCredits') }}
        <span v-if="credits">({{ credits.available_count }})</span>
      </button>
      <button
        v-if="credits && (credits.available_count > 0 || pendingRequestID)"
        type="button"
        class="text-red-600 hover:underline disabled:opacity-50 dark:text-red-400"
        :disabled="busy"
        @click="showConfirmation = true"
      >
        {{ t(pendingRequestID ? 'admin.accounts.cpr.retryReset' : 'admin.accounts.openaiQuotaReset.reset') }}
      </button>
    </div>
    <p v-if="message" role="status" class="text-[10px]" :class="failed ? 'text-amber-600 dark:text-amber-400' : 'text-emerald-600 dark:text-emerald-400'">
      {{ message }}
    </p>
    <ConfirmDialog
      :show="showConfirmation"
      :title="t('admin.accounts.openaiQuotaReset.confirmTitle')"
      :message="t(pendingRequestID ? 'admin.accounts.cpr.retryResetConfirm' : 'admin.accounts.cpr.resetConfirm')"
      :confirm-text="t('common.confirm')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="reset"
      @cancel="showConfirmation = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { consumeCPRResetCredit, queryCPRResetCredits, refreshCPRQuota, type CPRResetCredits } from '@/api/admin/accounts'
import type { AccountUsageInfo } from '@/types'

const props = defineProps<{ accountId: number }>()
const emit = defineEmits<{ refreshed: [usage: AccountUsageInfo]; reset: [] }>()
const { t } = useI18n()

const credits = ref<CPRResetCredits | null>(null)
const busy = ref(false)
const showConfirmation = ref(false)
const pendingRequestID = ref<string | null>(null)
const message = ref('')
const failed = ref(false)

const storageKey = (binding: string) => `cpr-quota-reset:${props.accountId}:${binding}`

async function run(action: () => Promise<void>, errorKey: string) {
  if (busy.value) return
  busy.value = true
  failed.value = false
  message.value = ''
  try {
    await action()
  } catch {
    failed.value = true
    message.value = t(errorKey)
  } finally {
    busy.value = false
  }
}

function refresh() {
  return run(async () => emit('refreshed', await refreshCPRQuota(props.accountId)), 'admin.accounts.cpr.refreshQuotaFailed')
}

function queryCredits() {
  return run(async () => {
    const result = await queryCPRResetCredits(props.accountId)
    pendingRequestID.value = sessionStorage.getItem(storageKey(result.binding))
    credits.value = result
  }, 'admin.accounts.cpr.queryResetCreditsFailed')
}

function reset() {
  showConfirmation.value = false
  const current = credits.value
  if (!current || (!pendingRequestID.value && current.available_count <= 0)) return

  return run(async () => {
    const key = storageKey(current.binding)
    const requestID = sessionStorage.getItem(key) || crypto.randomUUID()
    // Store before sending so a lost response can be retried with the same ID.
    sessionStorage.setItem(key, requestID)
    pendingRequestID.value = requestID
    const result = await consumeCPRResetCredit(props.accountId, current.binding, requestID)
    switch (result.code) {
      case 'reset':
      case 'already_redeemed':
        message.value = t('admin.accounts.cpr.resetConfirmed')
        emit('reset')
        break
      case 'no_credit':
        failed.value = true
        message.value = t('admin.accounts.openaiQuotaReset.noCreditsAvailable')
        break
      case 'nothing_to_reset':
        message.value = t('admin.accounts.cpr.nothingToReset')
        emit('reset')
        break
      default:
        throw new Error('Unconfirmed CPR reset outcome')
    }
    credits.value = null
    sessionStorage.removeItem(key)
    pendingRequestID.value = null
  }, 'admin.accounts.cpr.resetUnconfirmed')
}
</script>
