<template>
  <el-dialog
    v-model="visible"
    :title="isEdit ? $t('编辑站点') : $t('新建站点')"
    width="min(700px, calc(100vw - 32px))"
    align-center
    draggable
    destroy-on-close
    :close-on-click-modal="false"
    :before-close="beforeClose"
    class="site-editor-dialog"
  >
    <template #header>
      <div class="site-dialog-heading">
        <div>
          <div class="site-dialog-title">{{ isEdit ? $t('编辑站点') : $t('新建站点') }}</div>
          <div v-if="siteCode" class="site-dialog-code">{{ siteCode }}</div>
          <div class="site-dialog-subtitle">{{ $t('配置域名、应用服务及代理规则') }}</div>
        </div>
        <div class="site-dialog-head-actions">
          <span class="site-status-label">{{ form.enabled ? $t('已启用') : $t('已停用') }}</span>
          <el-switch v-model="form.enabled" />
        </div>
      </div>
    </template>

    <div v-loading="loading" class="site-editor">
      <section class="editor-section">
        <div class="editor-section-title">{{ $t('基本信息') }}</div>
        <el-form label-position="top">
          <div class="site-form-grid">
            <el-form-item :label="$t('站点名称')" required class="site-name">
              <el-input v-model="form.name" :placeholder="$t('主站 / API')" maxlength="128" />
            </el-form-item>
            <el-form-item :label="$t('协议')" required class="site-protocol">
              <el-radio-group v-model="form.protocol" @change="onProtocolChange">
                <el-radio-button value="http">HTTP</el-radio-button>
                <el-radio-button value="https">HTTPS</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item :label="$t('监听端口')" required class="site-port">
              <el-input-number v-model="form.listen_port" :min="1" :max="65535" controls-position="right" style="width: 100%" />
            </el-form-item>
          </div>

          <el-form-item required class="domain-field">
            <template #label>
              <span class="label-with-help">{{ $t('域名') }}
                <el-tooltip :content="$t('支持 *.example.com 通配域名与 * 默认站点；输入后按回车或逗号添加。')" placement="top">
                  <el-icon class="hint-icon"><InfoFilled /></el-icon>
                </el-tooltip>
              </span>
            </template>
            <div class="domain-tag-input" :class="{ 'has-error': domainError }" @click="focusDomainInput">
              <el-tag
                v-for="domain in domainTags"
                :key="domain"
                closable
                size="small"
                @close="removeDomain(domain)"
                @click.stop="editDomain(domain)"
              >{{ domain }}</el-tag>
              <input
                ref="domainInputRef"
                v-model="domainInput"
                class="domain-tag-field"
                :placeholder="domainTags.length ? $t('输入域名后回车...') : 'example.com 或 *.example.com'"
                @keydown="onDomainKeydown"
                @paste.prevent="onDomainPaste"
                @blur="commitDomain"
              />
            </div>
            <div v-if="domainError" class="domain-error">{{ domainError }}</div>
          </el-form-item>
        </el-form>
      </section>

      <div class="editor-divider"></div>

      <section class="editor-section">
        <div class="editor-section-title">{{ $t('应用服务') }}</div>
        <el-form label-position="top">
          <el-form-item :label="$t('选择应用服务')" required>
            <el-select v-model="form.application_code" :placeholder="$t('请选择应用服务')" style="width: 100%" filterable>
              <el-option
                v-for="app in applications"
                :key="app.code"
                :label="$t('{name}（{count} 个节点）', { name: app.name, count: app.nodes.length })"
                :value="app.code"
              />
            </el-select>
          </el-form-item>
        </el-form>

        <div v-if="selectedApplication" class="pool-summary">
          <div class="pool-summary-head">
            <div>
              <span class="pool-name">{{ selectedApplication.name }}</span>
              <el-tag size="small" effect="plain" style="margin-left: 8px">{{ strategyLabel(selectedApplication.strategy) }}</el-tag>
            </div>
            <el-button link type="primary" size="small" @click="goTo('/applications')">{{ $t('管理应用服务') }}</el-button>
          </div>
          <div class="tiny muted" style="margin: 4px 0 8px">
            {{ selectedApplication.health_check_enabled ? $t('健康检查 {type} {path}，每 {interval}s', { type: selectedApplication.health_check_type.toUpperCase(), path: selectedApplication.health_check_path, interval: selectedApplication.health_check_interval }) : $t('未启用健康检查') }}
          </div>
          <el-table :data="selectedApplication.nodes.slice(0, 5)" size="small">
            <el-table-column prop="address" :label="$t('节点地址')" min-width="220" show-overflow-tooltip />
            <el-table-column prop="weight" :label="$t('权重')" width="70" />
            <el-table-column prop="priority" :label="$t('优先级')" width="80" />
            <el-table-column :label="$t('状态')" width="80">
              <template #default="{ row }">
                <span class="status-dot" :class="row.healthy ? 'ok' : 'err'"></span>{{ row.healthy ? $t('健康') : $t('异常') }}
              </template>
            </el-table-column>
          </el-table>
          <div v-if="selectedApplication.nodes.length > 5" class="muted tiny" style="margin-top: 6px">
            {{ $t('仅展示前 5 个节点，共 {count} 个', { count: selectedApplication.nodes.length }) }}
          </div>
        </div>
        <el-alert v-else-if="!applications.length" type="info" :closable="false" show-icon :title="$t('还没有可用的应用服务')">
          <template #default>
            {{ $t('请先前往') }} <el-link type="primary" @click="goTo('/applications')">{{ $t('应用服务') }}</el-link> {{ $t('创建并添加后端节点。') }}
          </template>
        </el-alert>
      </section>

      <div class="editor-divider"></div>

      <section class="editor-section">
        <div class="editor-section-title">{{ $t('SSL 证书') }}</div>
        <template v-if="form.protocol === 'https'">
          <el-form label-position="top">
            <el-form-item :label="$t('SSL 证书')" required>
              <el-select v-model="form.certificate_code" :placeholder="$t('请选择证书')" style="width: 100%" filterable>
                <el-option v-for="c in usableCerts" :key="c.code" :label="`${c.name}（${c.domains.join(', ')}）`" :value="c.code" />
              </el-select>
              <div class="form-hint">{{ $t('需覆盖站点全部域名，前往') }} <el-link type="primary" @click="goTo('/certificates')">{{ $t('SSL 证书') }}</el-link> {{ $t('申请。') }}</div>
            </el-form-item>
            <el-form-item :label="$t('HTTP 自动跳转 HTTPS')">
              <el-switch v-model="form.redirect_https" :disabled="form.listen_port !== 443" />
              <span class="form-hint" style="margin-left: 10px">{{ $t('仅监听 443 时可用，将自动监听 80 并跳转。') }}</span>
            </el-form-item>
          </el-form>
        </template>
        <div v-else class="http-cert-placeholder">
          <el-icon :size="20"><Lock /></el-icon>
          <div>{{ $t('HTTP 站点无需证书') }}</div>
        </div>
      </section>

      <div class="editor-divider"></div>

      <el-collapse v-model="advancedOpen">
        <el-collapse-item name="advanced">
          <template #title>
            <div class="advanced-title">
              <span>{{ $t('高级配置') }}</span>
            </div>
          </template>
          <el-form label-position="top" class="advanced-form">
            <div class="advanced-groups">
              <div class="advanced-group">
                <div class="advanced-group-title">{{ $t('超时与请求体') }}</div>
                <div class="advanced-grid">
                  <el-form-item :label="$t('请求超时（秒）')">
                    <el-input-number v-model="form.proxy_timeout" :min="0" :max="3600" controls-position="right" style="width: 100%" />
                  </el-form-item>
                  <el-form-item :label="$t('Buffer 大小（字节）')">
                    <el-input-number v-model="form.options.bufferSize" :min="1024" :max="1048576" :step="1024" controls-position="right" style="width: 100%" />
                  </el-form-item>
                  <el-form-item :label="$t('最大请求体')" class="advanced-span">
                    <div class="body-size-control">
                      <el-checkbox v-model="bodyUnlimited">{{ $t('不限制') }}</el-checkbox>
                      <template v-if="!bodyUnlimited">
                        <el-input-number
                          v-model="bodyValue"
                          :min="0.01"
                          :max="bodyValueMax"
                          :step="1"
                          :precision="2"
                          controls-position="right"
                          style="flex: 1; min-width: 120px"
                        />
                        <el-select v-model="bodyUnit" style="width: 88px">
                          <el-option label="B" value="B" />
                          <el-option label="KB" value="KB" />
                          <el-option label="MB" value="MB" />
                          <el-option label="GB" value="GB" />
                          <el-option label="TB" value="TB" />
                        </el-select>
                      </template>
                    </div>
                  </el-form-item>
                  <el-form-item :label="$t('节点 SNI')" class="advanced-span">
                    <el-input v-model="form.options.upstreamSni" :placeholder="$t('默认使用节点地址')" />
                  </el-form-item>
                </div>
              </div>

              <div class="advanced-group">
                <div class="advanced-group-title">{{ $t('路径重写') }}</div>
                <div class="advanced-grid">
                  <el-form-item :label="$t('剥离路径前缀')">
                    <el-input v-model="form.options.stripPrefix" :placeholder="$t('例如 /api')" />
                  </el-form-item>
                  <el-form-item :label="$t('追加路径前缀')">
                    <el-input v-model="form.options.addPrefix" :placeholder="$t('例如 /v1')" />
                  </el-form-item>
                </div>
              </div>

              <div class="advanced-group">
                <div class="advanced-group-title">{{ $t('后端连接') }}</div>
                <div class="advanced-switches">
                  <el-checkbox v-model="form.options.upstreamTlsVerify">{{ $t('校验后端 TLS') }}</el-checkbox>
                  <el-checkbox v-model="form.options.keepAlive">{{ $t('保持长连接') }}</el-checkbox>
                  <el-checkbox v-model="form.options.useUpstreamHost">{{ $t('使用后端 Host 头') }}</el-checkbox>
                  <el-checkbox v-model="form.options.forwardClientIp">{{ $t('传递真实访问 IP') }}</el-checkbox>
                </div>
              </div>

              <div class="advanced-group">
                <div class="advanced-group-title">{{ $t('IP 访问控制') }}</div>
                <div class="advanced-grid ip-grid" :class="{ 'ip-grid-single': !form.options.ipMode }">
                  <el-form-item :label="$t('模式')">
                    <el-select v-model="form.options.ipMode" :placeholder="$t('不限制')" style="width: 100%">
                      <el-option :label="$t('不限制')" value="" />
                      <el-option :label="$t('仅允许列表')" value="allow" />
                      <el-option :label="$t('拒绝列表')" value="deny" />
                    </el-select>
                  </el-form-item>
                  <el-form-item v-if="form.options.ipMode" label="IP / CIDR">
                    <el-input v-model="ipListDraft" type="textarea" :rows="2" @blur="commitIPList" />
                  </el-form-item>
                </div>
              </div>

              <div class="advanced-group">
                <div class="advanced-group-title">{{ $t('站点防护') }}</div>
                <div class="protection-grid">
                  <div class="protection-card">
                    <div class="protection-head">
                      <span>{{ $t('并发连接限制') }}</span>
                      <el-switch v-model="form.options.connectionLimitEnabled" />
                    </div>
                    <div v-if="form.options.connectionLimitEnabled" class="protection-fields">
                      <div class="protection-field">
                        <span>{{ $t('最大并发') }}</span>
                        <el-input-number
                          v-model="form.options.connectionLimit"
                          :min="1"
                          :max="100000"
                          controls-position="right"
                        />
                      </div>
                    </div>
                  </div>

                  <div class="protection-card">
                    <div class="protection-head">
                      <span>{{ $t('每 IP 请求限流') }}</span>
                      <el-switch v-model="form.options.rateLimitEnabled" />
                    </div>
                    <div v-if="form.options.rateLimitEnabled" class="protection-fields">
                      <div class="protection-field">
                        <span>{{ $t('每秒') }}</span>
                        <el-input-number
                          v-model="form.options.rateLimitPerSecond"
                          :min="1"
                          :max="100000"
                          controls-position="right"
                        />
                      </div>
                      <div class="protection-field">
                        <span>{{ $t('突发') }}</span>
                        <el-input-number
                          v-model="form.options.rateLimitBurst"
                          :min="1"
                          :max="100000"
                          controls-position="right"
                        />
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <div class="advanced-group full">
                <div class="advanced-group-title">{{ $t('自定义请求头') }}</div>
                <div v-for="(h, i) in form.options.requestHeaders" :key="`req-${i}`" class="header-row">
                  <el-input v-model="h.name" :placeholder="$t('Header 名称')" style="width: 220px" />
                  <el-input v-model="h.value" :placeholder="$t('值；留空表示删除该头')" />
                  <el-button :icon="Delete" text type="danger" @click="form.options.requestHeaders.splice(i, 1)" />
                </div>
                <el-button text type="primary" :icon="Plus" @click="form.options.requestHeaders.push({ name: '', value: '' })">{{ $t('添加请求头') }}</el-button>
              </div>

              <div class="advanced-group full">
                <div class="advanced-group-title">{{ $t('自定义响应头') }}</div>
                <div v-for="(h, i) in form.options.responseHeaders" :key="`resp-${i}`" class="header-row">
                  <el-input v-model="h.name" :placeholder="$t('Header 名称')" style="width: 220px" />
                  <el-input v-model="h.value" :placeholder="$t('值；留空表示删除该头')" />
                  <el-button :icon="Delete" text type="danger" @click="form.options.responseHeaders.splice(i, 1)" />
                </div>
                <el-button text type="primary" :icon="Plus" @click="form.options.responseHeaders.push({ name: '', value: '' })">{{ $t('添加响应头') }}</el-button>
              </div>
            </div>
          </el-form>
        </el-collapse-item>
      </el-collapse>
    </div>

    <template #footer>
      <div class="site-dialog-footer">
        <span class="muted">{{ $t('配置保存后立即生效，无需重启') }}</span>
        <div>
          <el-button @click="closeEditor">{{ $t('取消') }}</el-button>
          <el-button type="primary" :loading="saving" :icon="Check" @click="save">{{ $t('保存并应用') }}</el-button>
        </div>
      </div>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Check, Delete, InfoFilled, Lock, Plus } from '@element-plus/icons-vue'
import { api } from '@/api/client'
import { t } from '@/i18n'
import type { Certificate, Page, Site, SiteInput, Application } from '@/api/types'

const props = defineProps<{
  modelValue: boolean
  siteId?: string
  template?: Record<string, any> | null
}>()
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  saved: []
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (value: boolean) => emit('update:modelValue', value),
})
const siteId = computed(() => props.siteId ?? '')
const isEdit = computed(() => siteId.value !== '')
const router = useRouter()
const loading = ref(false)
const saving = ref(false)
const applications = ref<Application[]>([])
const certificates = ref<Certificate[]>([])
const advancedOpen = ref<string[]>([])
const domainInput = ref('')
const domainInputRef = ref<HTMLInputElement>()
const domainError = ref('')
const siteCode = ref('')
const initialSnapshot = ref('')
const dirty = computed(
  () =>
    !saving.value &&
    initialSnapshot.value !== '' &&
    (JSON.stringify(form) !== initialSnapshot.value || domainInput.value.trim() !== ''),
)
const domainTags = computed(() => form.domains.map((d) => d.trim()).filter(Boolean))

const form = reactive<SiteInput>({
  name: '',
  enabled: true,
  listen_port: 80,
  domains: [''],
  protocol: 'http',
  application_code: '',
  certificate_code: '',
  redirect_https: false,
  proxy_timeout: 30,
  max_body_size: 0,
  remark: '',
  options: {
    stripPrefix: '',
    addPrefix: '',
    requestHeaders: [],
    responseHeaders: [],
    upstreamSni: '',
    upstreamTlsVerify: true,
    keepAlive: true,
    useUpstreamHost: false,
    forwardClientIp: true,
    bufferSize: 32768,
    ipMode: '',
    ipList: [],
    connectionLimitEnabled: false,
    connectionLimit: 100,
    rateLimitEnabled: false,
    rateLimitPerSecond: 10,
    rateLimitBurst: 20,
  },
})

const bodyUnitBytes: Record<string, number> = {
  B: 1,
  KB: 1024,
  MB: 1024 ** 2,
  GB: 1024 ** 3,
  TB: 1024 ** 4,
}
const bodyUnit = ref('MB')
const bodyUnlimited = computed({
  get: () => form.max_body_size === 0,
  set: (value: boolean) => {
    form.max_body_size = value ? 0 : 1024 ** 2
  },
})
const bodyValue = computed({
  get: () => form.max_body_size / bodyUnitBytes[bodyUnit.value],
  set: (value: number) => {
    form.max_body_size = Math.max(0, Math.round((Number(value) || 0) * bodyUnitBytes[bodyUnit.value]))
  },
})
const bodyValueMax = computed(() => Math.floor(1024 ** 4 / bodyUnitBytes[bodyUnit.value]))

function resetForm() {
  siteCode.value = ''
  Object.assign(form, {
    name: '',
    enabled: true,
    listen_port: 80,
    domains: [''],
    protocol: 'http',
    application_code: '',
    certificate_code: '',
    redirect_https: false,
    proxy_timeout: 30,
    max_body_size: 0,
    remark: '',
    options: {
      stripPrefix: '',
      addPrefix: '',
      requestHeaders: [],
      responseHeaders: [],
      upstreamSni: '',
      upstreamTlsVerify: true,
      keepAlive: true,
      useUpstreamHost: false,
      forwardClientIp: true,
      bufferSize: 32768,
      ipMode: '',
      ipList: [],
      connectionLimitEnabled: false,
      connectionLimit: 100,
      rateLimitEnabled: false,
      rateLimitPerSecond: 10,
      rateLimitBurst: 20,
    },
  })
  domainInput.value = ''
  domainError.value = ''
  refreshIPListDraft()
}

const ipListDraft = ref('')

function commitIPList() {
  form.options.ipList = ipListDraft.value
    .split(/[\n,，;；]/)
    .map((v) => v.trim())
    .filter(Boolean)
}

function refreshIPListDraft() {
  ipListDraft.value = form.options.ipList.join('\n')
}

const selectedApplication = computed(() => applications.value.find((u) => u.code === form.application_code))
const usableCerts = computed(() =>
  certificates.value.filter((c) => c.status === 'valid' || c.code === form.certificate_code),
)

function strategyLabel(strategy: string) {
  return t(
    {
      round_robin: '轮询',
      weighted_round_robin: '加权轮询',
      failover: '主备切换',
      ip_hash: 'IP Hash',
      least_connections: '最少连接',
    }[strategy] || strategy,
  )
}

function focusDomainInput() {
  domainInputRef.value?.focus()
}

function addDomainValues(raw: string): boolean {
  const values = raw
    .split(/[\n,，]+/)
    .map((v) => v.trim())
    .filter(Boolean)
  if (!values.length) return false
  const next = [...domainTags.value]
  for (const value of values) {
    if (value.includes('://') || value.includes('/') || /\s/.test(value)) {
      domainError.value = t('域名不能包含协议、路径或空格')
      return false
    }
    if (next.some((d) => d.toLowerCase() === value.toLowerCase())) {
      domainError.value = t('域名 {domain} 已存在', { domain: value })
      return false
    }
    next.push(value)
  }
  form.domains = next
  domainError.value = ''
  return true
}

function commitDomain() {
  const raw = domainInput.value.trim()
  if (!raw) {
    domainInput.value = ''
    domainError.value = ''
    return
  }
  if (addDomainValues(raw)) {
    domainInput.value = ''
  }
}

function onDomainKeydown(event: KeyboardEvent) {
  if (event.key === 'Enter' || event.key === ',' || event.key === '，') {
    event.preventDefault()
    commitDomain()
    return
  }
  if (event.key === 'Backspace' && !domainInput.value && domainTags.value.length) {
    event.preventDefault()
    removeDomain(domainTags.value[domainTags.value.length - 1])
  }
  if (event.key === 'Escape') {
    domainInput.value = ''
    domainError.value = ''
  }
}

function onDomainPaste(event: ClipboardEvent) {
  const text = event.clipboardData?.getData('text') || ''
  if (text) {
    domainInput.value = text
    addDomainValues(text)
    domainInput.value = domainError.value ? text : ''
  }
}

function removeDomain(domain: string) {
  form.domains = domainTags.value.filter((d) => d !== domain)
  if (!form.domains.length) form.domains = ['']
  domainError.value = ''
  focusDomainInput()
}

function editDomain(domain: string) {
  removeDomain(domain)
  domainInput.value = domain
  focusDomainInput()
}

function onProtocolChange(value: string | number | boolean) {
  if (value === 'https') {
    form.listen_port = 443
    form.redirect_https = true
  } else {
    form.listen_port = 80
    form.redirect_https = false
    form.certificate_code = ''
  }
}

function validate(): boolean {
  commitDomain()
  if (!form.name.trim()) {
    ElMessage.warning(t('请填写站点名称'))
    return false
  }
  if (domainError.value) {
    ElMessage.warning(domainError.value)
    return false
  }
  if (!domainTags.value.length) {
    ElMessage.warning(t('请至少填写一个域名'))
    return false
  }
  if (!form.application_code) {
    ElMessage.warning(t('请选择应用服务'))
    return false
  }
  if (form.protocol === 'https' && !form.certificate_code) {
    ElMessage.warning(t('HTTPS 站点必须选择 SSL 证书'))
    return false
  }
  return true
}

async function load() {
  loading.value = true
  try {
    const [ups, certs] = await Promise.all([
      api.get<Page<Application>>('/applications?page=1&page_size=500'),
      api.get<Page<Certificate>>('/certificates?page=1&page_size=500'),
    ])
    applications.value = ups.items ?? []
    certificates.value = certs.items ?? []
    if (isEdit.value) {
      const site = await api.get<Site>(`/sites/${siteId.value}`)
      siteCode.value = site.code
      Object.assign(form, {
        name: site.name,
        enabled: site.enabled,
        listen_port: site.listen_port,
        domains: site.domains.length ? [...site.domains] : [''],
        protocol: site.protocol,
        application_code: site.application_code,
        certificate_code: site.certificate_code ?? '',
        redirect_https: site.redirect_https,
        proxy_timeout: site.proxy_timeout,
        max_body_size: site.max_body_size,
        remark: site.remark,
        options: {
          ...form.options,
          ...site.options,
          ipMode: site.options.ipMode || '',
          ipList: [...(site.options.ipList ?? [])],
          requestHeaders: [...(site.options.requestHeaders ?? [])],
          responseHeaders: [...(site.options.responseHeaders ?? [])],
        },
      })
      domainInput.value = ''
      domainError.value = ''
      refreshIPListDraft()
      if (
        site.options.ipMode ||
        site.options.requestHeaders?.length ||
        site.options.responseHeaders?.length ||
        site.options.connectionLimitEnabled ||
        site.options.rateLimitEnabled
      ) {
        advancedOpen.value = ['advanced']
      }
    } else {
      resetForm()
      if (props.template) applyTemplate(props.template)
    }
  } catch (err) {
    ElMessage.error(err instanceof Error ? err.message : t('加载配置失败'))
  } finally {
    loading.value = false
    initialSnapshot.value = JSON.stringify(form)
  }
}

function applyTemplate(source: Record<string, any>) {
  form.name = t('{name} 副本', { name: String(source.name || t('站点')) })
  form.enabled = false
  form.listen_port = Number(source.listen_port) || 80
  form.domains = Array.isArray(source.domains) && source.domains.length ? [...source.domains] : ['']
  form.protocol = source.protocol === 'https' ? 'https' : 'http'
  form.application_code = String(source.application_code || '')
  form.certificate_code = String(source.certificate_code || '')
  form.redirect_https = Boolean(source.redirect_https)
  form.proxy_timeout = source.proxy_timeout === 0 ? 0 : (Number(source.proxy_timeout) || 30)
  form.max_body_size = Number(source.max_body_size) || 0
  form.remark = String(source.remark || '')
  if (source.options) {
    form.options = {
      ...form.options,
      ...source.options,
      ipMode: source.options.ipMode || '',
      ipList: [...(source.options.ipList ?? [])],
      requestHeaders: [...(source.options.requestHeaders ?? [])],
      responseHeaders: [...(source.options.responseHeaders ?? [])],
    }
  }
  domainInput.value = ''
  domainError.value = ''
  refreshIPListDraft()
}

async function save() {
  if (!validate()) return
  commitIPList()
  saving.value = true
  const payload: SiteInput = {
    ...form,
    name: form.name.trim(),
    domains: form.domains.map((d) => d.trim()).filter(Boolean),
    options: {
      ...form.options,
      requestHeaders: form.options.requestHeaders.filter((h) => h.name.trim()),
      responseHeaders: form.options.responseHeaders.filter((h) => h.name.trim()),
    },
  }
  try {
    if (isEdit.value) {
      await api.put(`/sites/${siteId.value}`, payload)
      ElMessage.success(t('站点已保存并应用'))
    } else {
      await api.post('/sites', payload)
      ElMessage.success(t('站点已创建并应用'))
    }
    initialSnapshot.value = JSON.stringify(form)
    emit('saved')
    visible.value = false
  } catch (err) {
    const message = err instanceof Error ? err.message : t('保存失败')
    ElMessageBox.alert(message, t('保存失败'), { type: 'error' })
  } finally {
    saving.value = false
  }
}

watch(
  () => props.modelValue,
  (open) => {
    if (open) load()
  },
  { immediate: true },
)
watch(
  () => props.siteId,
  () => {
    if (visible.value) load()
  },
)

function beforeUnload(e: BeforeUnloadEvent) {
  if (!dirty.value) return
  e.preventDefault()
  e.returnValue = ''
}

async function beforeClose(done: () => void) {
  if (!dirty.value) {
    done()
    return
  }
  try {
    await ElMessageBox.confirm(t('当前修改尚未保存，确认关闭？'), t('未保存的修改'), { type: 'warning' })
    done()
  } catch {
    // keep editing
  }
}

async function closeEditor() {
  if (!dirty.value) {
    visible.value = false
    return
  }
  try {
    await ElMessageBox.confirm(t('当前修改尚未保存，确认关闭？'), t('未保存的修改'), { type: 'warning' })
    visible.value = false
  } catch {
    // keep editing
  }
}

async function goTo(path: string) {
  if (dirty.value) {
    try {
      await ElMessageBox.confirm(t('当前修改尚未保存，确认离开？'), t('未保存的修改'), { type: 'warning' })
    } catch {
      return
    }
  }
  visible.value = false
  router.push(path)
}

window.addEventListener('beforeunload', beforeUnload)
onBeforeUnmount(() => window.removeEventListener('beforeunload', beforeUnload))
</script>
