<template>
  <BaseDialog
    :show="show"
    :title="t('admin.accounts.dataImportTitle')"
    width="wide"
    close-on-click-outside
    @close="handleClose"
  >
    <form id="import-data-form" class="space-y-4" @submit.prevent="handleImport">
      <div class="text-sm text-gray-600 dark:text-dark-300">
        {{ t('admin.accounts.dataImportHint') }}
      </div>
      <div
        class="rounded-lg border border-amber-200 bg-amber-50 p-3 text-xs text-amber-600 dark:border-amber-800 dark:bg-amber-900/20 dark:text-amber-400"
      >
        {{ t('admin.accounts.dataImportWarning') }}
      </div>

      <!-- Import Defaults Panel (collapsible) -->
      <div class="rounded-lg border border-gray-200 dark:border-dark-600">
        <button
          type="button"
          class="flex w-full items-center justify-between px-4 py-3 text-sm font-medium text-gray-700 dark:text-gray-300"
          @click="showDefaults = !showDefaults"
        >
          <span>{{ t('admin.accounts.importDefaults') }}</span>
          <svg
            class="h-4 w-4 transition-transform"
            :class="showDefaults && 'rotate-180'"
            fill="none" viewBox="0 0 24 24" stroke="currentColor"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
          </svg>
        </button>
        <div v-if="showDefaults" class="space-y-4 border-t border-gray-200 px-4 py-4 dark:border-dark-600">
          <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('admin.accounts.importDefaultsHint') }}</p>

          <!-- Account Role -->
          <div>
            <label class="input-label">{{ t('admin.accounts.accountRole') }}</label>
            <div class="mt-1 flex rounded-lg bg-gray-100 p-1 dark:bg-dark-700">
              <button type="button" @click="defaults.role = 'child'" :class="['flex flex-1 items-center justify-center rounded-md px-3 py-1.5 text-sm font-medium transition-all', defaults.role === 'child' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-600 dark:text-white' : 'text-gray-600 hover:text-gray-900 dark:text-gray-400']">{{ t('admin.accounts.roleChild') }}</button>
              <button type="button" @click="defaults.role = 'parent'" :class="['flex flex-1 items-center justify-center rounded-md px-3 py-1.5 text-sm font-medium transition-all', defaults.role === 'parent' ? 'bg-white text-orange-600 shadow-sm dark:bg-dark-600 dark:text-orange-400' : 'text-gray-600 hover:text-gray-900 dark:text-gray-400']">{{ t('admin.accounts.roleParent') }}</button>
            </div>
          </div>

          <!-- Proxy Assignment -->
          <div>
            <label class="input-label">{{ t('admin.accounts.proxyMode') }}</label>
            <div class="mt-1 flex rounded-lg bg-gray-100 p-1 dark:bg-dark-700">
              <button type="button" @click="defaults.proxyMode = 'manual'" :class="['flex flex-1 items-center justify-center rounded-md px-3 py-1.5 text-xs font-medium transition-all', defaults.proxyMode === 'manual' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-600 dark:text-white' : 'text-gray-600 dark:text-gray-400']">{{ t('admin.accounts.proxyModeManual') }}</button>
              <button type="button" @click="defaults.proxyMode = 'random'" :class="['flex flex-1 items-center justify-center rounded-md px-3 py-1.5 text-xs font-medium transition-all', defaults.proxyMode === 'random' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-600 dark:text-white' : 'text-gray-600 dark:text-gray-400']">{{ t('admin.accounts.proxyModeRandom') }}</button>
              <button type="button" @click="defaults.proxyMode = 'balanced'" :class="['flex flex-1 items-center justify-center rounded-md px-3 py-1.5 text-xs font-medium transition-all', defaults.proxyMode === 'balanced' ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-600 dark:text-white' : 'text-gray-600 dark:text-gray-400']">{{ t('admin.accounts.proxyModeBalanced') }}</button>
            </div>
            <div v-if="defaults.proxyMode !== 'manual'" class="mt-2">
              <label class="input-label text-xs">{{ t('admin.accounts.proxyPool') }}</label>
              <div class="mt-1 max-h-32 overflow-auto rounded-lg border border-gray-200 p-2 dark:border-dark-600">
                <label v-for="p in proxies" :key="p.id" class="flex items-center gap-2 py-1 text-sm">
                  <input type="checkbox" :checked="defaults.proxyIds.includes(p.id)" @change="toggleProxyId(p.id)" class="rounded border-gray-300 text-primary-600 focus:ring-primary-500" />
                  <span class="text-gray-700 dark:text-gray-300">{{ p.name || `Proxy #${p.id}` }}</span>
                </label>
                <div v-if="!proxies.length" class="text-xs text-gray-400">{{ t('common.noData') }}</div>
              </div>
            </div>
          </div>

          <!-- Priority, Concurrency, Rate Multiplier -->
          <div class="grid grid-cols-3 gap-3">
            <div>
              <label class="input-label text-xs">{{ t('admin.accounts.priority') }}</label>
              <input v-model.number="defaults.priority" type="number" min="1" class="input text-sm" />
            </div>
            <div>
              <label class="input-label text-xs">{{ t('admin.accounts.concurrency') }}</label>
              <input v-model.number="defaults.concurrency" type="number" min="1" class="input text-sm" />
            </div>
            <div>
              <label class="input-label text-xs">{{ t('admin.accounts.billingRateMultiplier') }}</label>
              <input v-model.number="defaults.rateMultiplier" type="number" min="0" step="0.001" class="input text-sm" />
            </div>
          </div>

          <!-- Group selection -->
          <div>
            <label class="input-label text-xs">{{ t('admin.accounts.columns.groups') }}</label>
            <div class="mt-1 max-h-32 overflow-auto rounded-lg border border-gray-200 p-2 dark:border-dark-600">
              <label v-for="g in groups" :key="g.id" class="flex items-center gap-2 py-1 text-sm">
                <input type="checkbox" :checked="defaults.groupIds.includes(g.id)" @change="toggleGroupId(g.id)" class="rounded border-gray-300 text-primary-600 focus:ring-primary-500" />
                <span class="text-gray-700 dark:text-gray-300">{{ g.name }}</span>
              </label>
              <div v-if="!groups.length" class="text-xs text-gray-400">{{ t('common.noData') }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- File picker -->
      <div>
        <label class="input-label">{{ t('admin.accounts.dataImportFile') }}</label>
        <div
          class="flex items-center justify-between gap-3 rounded-lg border border-dashed border-gray-300 bg-gray-50 px-4 py-3 dark:border-dark-600 dark:bg-dark-800"
        >
          <div class="min-w-0">
            <div class="truncate text-sm text-gray-700 dark:text-dark-200">
              {{ fileName || t('admin.accounts.dataImportSelectFile') }}
            </div>
            <div class="text-xs text-gray-500 dark:text-dark-400">JSON (.json)</div>
          </div>
          <button type="button" class="btn btn-secondary shrink-0" @click="openFilePicker">
            {{ t('common.chooseFile') }}
          </button>
        </div>
        <input
          ref="fileInput"
          type="file"
          class="hidden"
          accept="application/json,.json"
          @change="handleFileChange"
        />
      </div>

      <div
        v-if="result"
        class="space-y-2 rounded-xl border border-gray-200 p-4 dark:border-dark-700"
      >
        <div class="text-sm font-medium text-gray-900 dark:text-white">
          {{ t('admin.accounts.dataImportResult') }}
        </div>
        <div class="text-sm text-gray-700 dark:text-dark-300">
          {{ t('admin.accounts.dataImportResultSummary', result) }}
        </div>

        <div v-if="errorItems.length" class="mt-2">
          <div class="text-sm font-medium text-red-600 dark:text-red-400">
            {{ t('admin.accounts.dataImportErrors') }}
          </div>
          <div
            class="mt-2 max-h-48 overflow-auto rounded-lg bg-gray-50 p-3 font-mono text-xs dark:bg-dark-800"
          >
            <div v-for="(item, idx) in errorItems" :key="idx" class="whitespace-pre-wrap">
              {{ item.kind }} {{ item.name || item.proxy_key || '-' }} — {{ item.message }}
            </div>
          </div>
        </div>
      </div>
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <button class="btn btn-secondary" type="button" :disabled="importing" @click="handleClose">
          {{ t('common.cancel') }}
        </button>
        <button
          class="btn btn-primary"
          type="submit"
          form="import-data-form"
          :disabled="importing"
        >
          {{ importing ? t('admin.accounts.dataImporting') : t('admin.accounts.dataImportButton') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { adminAPI } from '@/api/admin'
import { useAppStore } from '@/stores/app'
import type { AdminDataImportResult, Proxy, AdminGroup } from '@/types'

interface Props {
  show: boolean
  proxies: Proxy[]
  groups: AdminGroup[]
}

interface Emits {
  (e: 'close'): void
  (e: 'imported'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const appStore = useAppStore()

const STORAGE_KEY = 'sub2api_import_defaults'

interface ImportDefaults {
  role: string
  proxyMode: string
  proxyIds: number[]
  groupIds: number[]
  priority: number
  concurrency: number
  rateMultiplier: number
}

const loadDefaults = (): ImportDefaults => {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) return { ...defaultValues(), ...JSON.parse(raw) }
  } catch { /* ignore */ }
  return defaultValues()
}

const defaultValues = (): ImportDefaults => ({
  role: 'child',
  proxyMode: 'manual',
  proxyIds: [],
  groupIds: [],
  priority: 1,
  concurrency: 10,
  rateMultiplier: 1
})

const saveDefaults = (d: ImportDefaults) => {
  try { localStorage.setItem(STORAGE_KEY, JSON.stringify(d)) } catch { /* ignore */ }
}

const importing = ref(false)
const file = ref<File | null>(null)
const result = ref<AdminDataImportResult | null>(null)
const showDefaults = ref(false)
const defaults = reactive<ImportDefaults>(loadDefaults())

const fileInput = ref<HTMLInputElement | null>(null)
const fileName = computed(() => file.value?.name || '')

const errorItems = computed(() => result.value?.errors || [])

const toggleProxyId = (id: number) => {
  const idx = defaults.proxyIds.indexOf(id)
  if (idx >= 0) defaults.proxyIds.splice(idx, 1)
  else defaults.proxyIds.push(id)
}

const toggleGroupId = (id: number) => {
  const idx = defaults.groupIds.indexOf(id)
  if (idx >= 0) defaults.groupIds.splice(idx, 1)
  else defaults.groupIds.push(id)
}

watch(
  () => props.show,
  (open) => {
    if (open) {
      file.value = null
      result.value = null
      if (fileInput.value) {
        fileInput.value.value = ''
      }
      // Restore saved defaults
      const saved = loadDefaults()
      Object.assign(defaults, saved)
    }
  }
)

const openFilePicker = () => {
  fileInput.value?.click()
}

const handleFileChange = (event: Event) => {
  const target = event.target as HTMLInputElement
  file.value = target.files?.[0] || null
}

const handleClose = () => {
  if (importing.value) return
  emit('close')
}

const readFileAsText = async (sourceFile: File): Promise<string> => {
  if (typeof sourceFile.text === 'function') {
    return sourceFile.text()
  }

  if (typeof sourceFile.arrayBuffer === 'function') {
    const buffer = await sourceFile.arrayBuffer()
    return new TextDecoder().decode(buffer)
  }

  return await new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result ?? ''))
    reader.onerror = () => reject(reader.error || new Error('Failed to read file'))
    reader.readAsText(sourceFile)
  })
}

const handleImport = async () => {
  if (!file.value) {
    appStore.showError(t('admin.accounts.dataImportSelectFile'))
    return
  }

  importing.value = true
  try {
    const text = await readFileAsText(file.value)
    const dataPayload = JSON.parse(text)

    // Build defaults payload for backend
    const importDefaults: Record<string, unknown> = {
      account_role: defaults.role,
      priority: defaults.priority,
      concurrency: defaults.concurrency,
      rate_multiplier: defaults.rateMultiplier
    }
    if (defaults.proxyMode !== 'manual' && defaults.proxyIds.length > 0) {
      importDefaults.proxy_mode = defaults.proxyMode
      importDefaults.proxy_ids = defaults.proxyIds
    }
    if (defaults.groupIds.length > 0) {
      importDefaults.group_ids = defaults.groupIds
    }

    const res = await adminAPI.accounts.importData({
      data: dataPayload,
      skip_default_group_bind: true,
      defaults: importDefaults
    })

    result.value = res

    // Save defaults on successful import
    saveDefaults({ ...defaults })

    const msgParams: Record<string, unknown> = {
      account_created: res.account_created,
      account_failed: res.account_failed,
      proxy_created: res.proxy_created,
      proxy_reused: res.proxy_reused,
      proxy_failed: res.proxy_failed,
    }
    if (res.account_failed > 0 || res.proxy_failed > 0) {
      appStore.showError(t('admin.accounts.dataImportCompletedWithErrors', msgParams))
    } else {
      appStore.showSuccess(t('admin.accounts.dataImportSuccess', msgParams))
      emit('imported')
    }
  } catch (error: any) {
    if (error instanceof SyntaxError) {
      appStore.showError(t('admin.accounts.dataImportParseFailed'))
    } else {
      appStore.showError(error?.message || t('admin.accounts.dataImportFailed'))
    }
  } finally {
    importing.value = false
  }
}
</script>
