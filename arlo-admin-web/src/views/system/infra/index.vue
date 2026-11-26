<template>
  <div class="page-container infra-page" v-loading="loading">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="文件存储" name="storage">
        <el-form ref="storageFormRef" :model="storageForm" :rules="storageRules" label-width="148px" label-position="right" class="infra-form">
          <el-form-item label="驱动" prop="driver">
            <el-radio-group v-model="storageForm.driver">
              <el-radio value="local">本地</el-radio>
              <el-radio value="oss">阿里云 OSS</el-radio>
              <el-radio value="minio">MinIO</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="最大上传(字节)" prop="maxSize">
            <div class="field-inline">
              <el-input-number v-model="storageForm.maxSize" :min="1024" :step="1048576" controls-position="right" style="width: 280px" />
              <span class="field-tip-inline">约 {{ formatMB(storageForm.maxSize) }} MB</span>
            </div>
          </el-form-item>
          <el-form-item label="允许扩展名" prop="allowedExtsText">
            <div class="field-stack">
              <el-input
                v-model="storageForm.allowedExtsText"
                type="textarea"
                :rows="3"
                placeholder="jpg, png, pdf …"
              />
              <div class="field-tip">
                逗号或换行分隔；可点
                <el-button link type="primary" @click="fillDefaultExts">恢复默认</el-button>
                填回内置白名单
              </div>
            </div>
          </el-form-item>
          <template v-if="storageForm.driver === 'local'">
            <el-form-item label="本地路径" prop="localPath">
              <div class="field-stack">
                <el-input v-model="storageForm.localPath" placeholder="相对项目根即可，如 uploads/" />
                <div class="field-tip">不必填绝对路径；相对路径按项目根解析，也可填绝对路径</div>
              </div>
            </el-form-item>
          </template>
          <template v-else-if="storageForm.driver === 'oss'">
            <el-form-item label="Endpoint" prop="oss.endpoint">
              <el-input v-model="storageForm.oss.endpoint" placeholder="oss-cn-hangzhou.aliyuncs.com" />
            </el-form-item>
            <el-form-item label="AccessKey ID" prop="oss.accessKeyId">
              <el-input v-model="storageForm.oss.accessKeyId" />
            </el-form-item>
            <el-form-item label="AccessKey Secret">
              <el-input
                v-model="storageForm.oss.accessKeySecret"
                type="password"
                show-password
                :placeholder="ossSecretHint"
              />
            </el-form-item>
            <el-form-item label="Bucket" prop="oss.bucketName">
              <el-input v-model="storageForm.oss.bucketName" />
            </el-form-item>
          </template>
          <template v-else-if="storageForm.driver === 'minio'">
            <el-form-item label="Endpoint" prop="minio.endpoint">
              <el-input v-model="storageForm.minio.endpoint" placeholder="127.0.0.1:9000（勿带协议）" />
            </el-form-item>
            <el-form-item label="AccessKey ID" prop="minio.accessKeyId">
              <el-input v-model="storageForm.minio.accessKeyId" />
            </el-form-item>
            <el-form-item label="AccessKey Secret">
              <el-input
                v-model="storageForm.minio.accessKeySecret"
                type="password"
                show-password
                :placeholder="minioSecretHint"
              />
            </el-form-item>
            <el-form-item label="Bucket" prop="minio.bucketName">
              <el-input v-model="storageForm.minio.bucketName" />
            </el-form-item>
            <el-form-item label="使用 SSL">
              <el-switch v-model="storageForm.minio.useSSL" />
            </el-form-item>
          </template>
          <el-form-item>
            <el-button v-permission="'sys:infra:edit'" type="primary" :loading="savingStorage" @click="saveStorage">保存</el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <el-tab-pane label="短信" name="sms">
        <el-form ref="smsFormRef" :model="smsForm" :rules="smsRules" label-width="148px" label-position="right" class="infra-form">
          <el-form-item label="服务商" prop="provider">
            <el-radio-group v-model="smsForm.provider">
              <el-radio value="off">关闭</el-radio>
              <el-radio value="aliyun">阿里云</el-radio>
              <el-radio value="tencent">腾讯云</el-radio>
            </el-radio-group>
          </el-form-item>

          <template v-if="smsForm.provider !== 'off'">
            <el-form-item label="验证码有效期" prop="codeTTL">
              <div class="field-inline">
                <el-input-number v-model="smsForm.codeTTL" :min="1" :step="30" controls-position="right" style="width: 200px" />
                <span class="field-tip-inline">秒</span>
              </div>
            </el-form-item>
            <el-form-item label="重发间隔" prop="resendInterval">
              <div class="field-inline">
                <el-input-number v-model="smsForm.resendInterval" :min="1" :step="10" controls-position="right" style="width: 200px" />
                <span class="field-tip-inline">秒</span>
              </div>
            </el-form-item>
          </template>

          <template v-if="smsForm.provider === 'aliyun'">
            <el-form-item label="AccessKey ID" prop="aliyun.accessKeyId" required>
              <el-input v-model="smsForm.aliyun.accessKeyId" placeholder="请输入 AccessKey ID" />
            </el-form-item>
            <el-form-item label="AccessKey Secret" prop="aliyun.accessKeySecret" required>
              <el-input
                v-model="smsForm.aliyun.accessKeySecret"
                type="password"
                show-password
                :placeholder="aliyunSecretHint"
              />
            </el-form-item>
            <el-form-item label="签名" prop="aliyun.signName" required>
              <el-input v-model="smsForm.aliyun.signName" placeholder="请输入短信签名" />
            </el-form-item>
            <el-form-item label="模板 Code" prop="aliyun.templateCode" required>
              <el-input v-model="smsForm.aliyun.templateCode" placeholder="请输入模板 Code" />
            </el-form-item>
          </template>

          <template v-if="smsForm.provider === 'tencent'">
            <el-form-item label="SecretId" prop="tencent.secretId" required>
              <el-input v-model="smsForm.tencent.secretId" placeholder="请输入 SecretId" />
            </el-form-item>
            <el-form-item label="SecretKey" prop="tencent.secretKey" required>
              <el-input
                v-model="smsForm.tencent.secretKey"
                type="password"
                show-password
                :placeholder="tencentSecretHint"
              />
            </el-form-item>
            <el-form-item label="SdkAppId" prop="tencent.sdkAppId" required>
              <el-input v-model="smsForm.tencent.sdkAppId" placeholder="请输入 SdkAppId" />
            </el-form-item>
            <el-form-item label="签名" prop="tencent.signName" required>
              <el-input v-model="smsForm.tencent.signName" placeholder="请输入短信签名" />
            </el-form-item>
            <el-form-item label="模板 ID" prop="tencent.templateId" required>
              <el-input v-model="smsForm.tencent.templateId" placeholder="请输入模板 ID" />
            </el-form-item>
          </template>

          <el-form-item>
            <el-button v-permission="'sys:infra:edit'" type="primary" :loading="savingSMS" @click="saveSMS">保存</el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { showRequestError } from '@/utils/requestError'
import {
  getInfraConfig,
  updateInfraStorage,
  updateInfraSMS,
} from '@/api/modules/sysconfig'

const loading = ref(false)
const savingStorage = ref(false)
const savingSMS = ref(false)
const activeTab = ref('storage')
const storageFormRef = ref<FormInstance>()
const smsFormRef = ref<FormInstance>()

const ossSecretSet = ref(false)
const minioSecretSet = ref(false)
const aliyunSecretSet = ref(false)
const tencentSecretSet = ref(false)

const storageForm = reactive({
  driver: 'local',
  maxSize: 52428800,
  allowedExtsText: '',
  localPath: 'uploads/',
  oss: {
    endpoint: '',
    accessKeyId: '',
    accessKeySecret: '',
    bucketName: '',
  },
  minio: {
    endpoint: '',
    accessKeyId: '',
    accessKeySecret: '',
    bucketName: '',
    useSSL: false,
  },
})

const smsForm = reactive({
  provider: 'off',
  codeTTL: 300,
  resendInterval: 60,
  aliyun: {
    accessKeyId: '',
    accessKeySecret: '',
    signName: '',
    templateCode: '',
  },
  tencent: {
    secretId: '',
    secretKey: '',
    sdkAppId: '',
    signName: '',
    templateId: '',
  },
})

const ossSecretHint = computed(() =>
  ossSecretSet.value ? '已配置，留空不修改' : '请输入 AccessKey Secret',
)
const minioSecretHint = computed(() =>
  minioSecretSet.value ? '已配置，留空不修改' : '请输入 AccessKey Secret',
)
const aliyunSecretHint = computed(() =>
  aliyunSecretSet.value ? '已配置，留空不修改' : '请输入 AccessKey Secret',
)
const tencentSecretHint = computed(() =>
  tencentSecretSet.value ? '已配置，留空不修改' : '请输入 SecretKey',
)

const storageRules: FormRules = {
  driver: [{ required: true, message: '请选择驱动', trigger: 'change' }],
  maxSize: [{ required: true, message: '请填写最大上传大小', trigger: 'blur' }],
  localPath: [
    {
      validator: (_r, v, cb) => {
        if (storageForm.driver === 'local' && !String(v || '').trim()) {
          cb(new Error('本地路径不能为空'))
          return
        }
        cb()
      },
      trigger: 'blur',
    },
  ],
}

function requireWhen(provider: 'aliyun' | 'tencent', message: string) {
  return {
    validator: (_r: unknown, v: unknown, cb: (e?: Error) => void) => {
      if (smsForm.provider !== provider) {
        cb()
        return
      }
      if (!String(v ?? '').trim()) {
        cb(new Error(message))
        return
      }
      cb()
    },
    trigger: 'blur',
  }
}

function requireSecretWhen(provider: 'aliyun' | 'tencent', alreadySet: () => boolean, message: string) {
  return {
    validator: (_r: unknown, v: unknown, cb: (e?: Error) => void) => {
      if (smsForm.provider !== provider) {
        cb()
        return
      }
      if (alreadySet()) {
        cb()
        return
      }
      if (!String(v ?? '').trim()) {
        cb(new Error(message))
        return
      }
      cb()
    },
    trigger: 'blur',
  }
}

const smsRules: FormRules = {
  provider: [{ required: true, message: '请选择服务商', trigger: 'change' }],
  codeTTL: [{ required: true, type: 'number', min: 1, message: '请填写验证码有效期（秒）', trigger: 'blur' }],
  resendInterval: [{ required: true, type: 'number', min: 1, message: '请填写重发间隔（秒）', trigger: 'blur' }],
  'aliyun.accessKeyId': [requireWhen('aliyun', '请填写 AccessKey ID')],
  'aliyun.accessKeySecret': [requireSecretWhen('aliyun', () => aliyunSecretSet.value, '请填写 AccessKey Secret')],
  'aliyun.signName': [requireWhen('aliyun', '请填写短信签名')],
  'aliyun.templateCode': [requireWhen('aliyun', '请填写模板 Code')],
  'tencent.secretId': [requireWhen('tencent', '请填写 SecretId')],
  'tencent.secretKey': [requireSecretWhen('tencent', () => tencentSecretSet.value, '请填写 SecretKey')],
  'tencent.sdkAppId': [requireWhen('tencent', '请填写 SdkAppId')],
  'tencent.signName': [requireWhen('tencent', '请填写短信签名')],
  'tencent.templateId': [requireWhen('tencent', '请填写模板 ID')],
}

function formatMB(n: number) {
  if (!n || n <= 0) return '0'
  return (n / (1024 * 1024)).toFixed(1)
}

const DEFAULT_ALLOWED_EXTS = [
  'jpg', 'jpeg', 'png', 'gif', 'webp', 'bmp', 'ico', 'svg',
  'mp3', 'wav', 'mp4', 'webm', 'mov', 'avi',
  'pdf', 'doc', 'docx', 'xls', 'xlsx', 'ppt', 'pptx', 'txt', 'csv', 'md',
  'zip', 'rar', '7z',
]

function parseExts(text: string): string[] {
  return String(text || '')
    .split(/[,，\s\n]+/)
    .map((s) => s.trim().replace(/^\./, '').toLowerCase())
    .filter(Boolean)
}

function fillDefaultExts() {
  storageForm.allowedExtsText = DEFAULT_ALLOWED_EXTS.join(', ')
}

function isMaskedSecret(v: string) {
  return !v || v === '****'
}

/** 将后端 duration（如 5m0s / 60s）转为秒 */
function durationToSeconds(v: string | number | undefined, fallback: number): number {
  if (typeof v === 'number' && Number.isFinite(v) && v > 0) return Math.floor(v)
  const s = String(v || '').trim()
  if (!s) return fallback
  if (/^\d+$/.test(s)) return Math.max(1, Number(s))
  const m = s.match(/^(?:(\d+)h)?(?:(\d+)m)?(?:(\d+(?:\.\d+)?)s)?$/)
  if (!m || (!m[1] && !m[2] && !m[3])) return fallback
  const hours = Number(m[1] || 0)
  const mins = Number(m[2] || 0)
  const secs = Number(m[3] || 0)
  const total = Math.floor(hours * 3600 + mins * 60 + secs)
  return total > 0 ? total : fallback
}

async function load() {
  loading.value = true
  try {
    const res = await getInfraConfig()
    const data = res.data
    const st = data.storage
    storageForm.driver = st.driver || 'local'
    storageForm.maxSize = st.maxSize || 52428800
    storageForm.allowedExtsText = (st.allowedExts || []).join(', ')
    storageForm.localPath = st.localPath || 'uploads/'
    storageForm.oss.endpoint = st.oss?.endpoint || ''
    storageForm.oss.accessKeyId = st.oss?.accessKeyId || ''
    storageForm.oss.accessKeySecret = ''
    storageForm.oss.bucketName = st.oss?.bucketName || ''
    ossSecretSet.value = !!st.oss?.secretSet
    storageForm.minio.endpoint = st.minio?.endpoint || ''
    storageForm.minio.accessKeyId = st.minio?.accessKeyId || ''
    storageForm.minio.accessKeySecret = ''
    storageForm.minio.bucketName = st.minio?.bucketName || ''
    storageForm.minio.useSSL = !!st.minio?.useSSL
    minioSecretSet.value = !!st.minio?.secretSet

    const sm = data.sms
    smsForm.provider = sm.provider || 'off'
    smsForm.codeTTL = durationToSeconds(sm.codeTTL, 300)
    smsForm.resendInterval = durationToSeconds(sm.resendInterval, 60)
    smsForm.aliyun.accessKeyId = sm.aliyun?.accessKeyId || ''
    smsForm.aliyun.accessKeySecret = ''
    smsForm.aliyun.signName = sm.aliyun?.signName || ''
    smsForm.aliyun.templateCode = sm.aliyun?.templateCode || ''
    aliyunSecretSet.value = !!sm.aliyun?.secretSet
    smsForm.tencent.secretId = sm.tencent?.secretId || ''
    smsForm.tencent.secretKey = ''
    smsForm.tencent.sdkAppId = sm.tencent?.sdkAppId || ''
    smsForm.tencent.signName = sm.tencent?.signName || ''
    smsForm.tencent.templateId = sm.tencent?.templateId || ''
    tencentSecretSet.value = !!sm.tencent?.secretSet
  } catch (e) {
    showRequestError(e, '加载基础设施配置失败')
  } finally {
    loading.value = false
  }
}

async function saveStorage() {
  await storageFormRef.value?.validate().catch(() => Promise.reject())
  savingStorage.value = true
  try {
    const ossSecret = storageForm.oss.accessKeySecret
    const minioSecret = storageForm.minio.accessKeySecret
    await updateInfraStorage({
      driver: storageForm.driver,
      maxSize: storageForm.maxSize,
      allowedExts: parseExts(storageForm.allowedExtsText),
      localPath: storageForm.localPath,
      oss: {
        endpoint: storageForm.oss.endpoint,
        accessKeyId: storageForm.oss.accessKeyId,
        accessKeySecret: isMaskedSecret(ossSecret) ? '' : ossSecret,
        bucketName: storageForm.oss.bucketName,
      },
      minio: {
        endpoint: storageForm.minio.endpoint,
        accessKeyId: storageForm.minio.accessKeyId,
        accessKeySecret: isMaskedSecret(minioSecret) ? '' : minioSecret,
        bucketName: storageForm.minio.bucketName,
        useSSL: storageForm.minio.useSSL,
      },
    })
    ElMessage.success('存储配置已保存并生效')
    await load()
  } catch (e) {
    showRequestError(e, '保存存储配置失败')
  } finally {
    savingStorage.value = false
  }
}

async function saveSMS() {
  await smsFormRef.value?.validate().catch(() => Promise.reject())
  savingSMS.value = true
  try {
    const aliSecret = smsForm.aliyun.accessKeySecret
    const txSecret = smsForm.tencent.secretKey
    const ttlPayload =
      smsForm.provider === 'off'
        ? { codeTTL: '', resendInterval: '' }
        : {
            codeTTL: `${Math.max(1, Math.floor(smsForm.codeTTL))}s`,
            resendInterval: `${Math.max(1, Math.floor(smsForm.resendInterval))}s`,
          }
    await updateInfraSMS({
      provider: smsForm.provider,
      ...ttlPayload,
      aliyun: {
        accessKeyId: smsForm.aliyun.accessKeyId,
        accessKeySecret: isMaskedSecret(aliSecret) ? '' : aliSecret,
        signName: smsForm.aliyun.signName,
        templateCode: smsForm.aliyun.templateCode,
      },
      tencent: {
        secretId: smsForm.tencent.secretId,
        secretKey: isMaskedSecret(txSecret) ? '' : txSecret,
        sdkAppId: smsForm.tencent.sdkAppId,
        signName: smsForm.tencent.signName,
        templateId: smsForm.tencent.templateId,
      },
    })
    ElMessage.success('短信配置已保存并生效')
    await load()
  } catch (e) {
    showRequestError(e, '保存短信配置失败')
  } finally {
    savingSMS.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.infra-form {
  max-width: 720px;
  margin-top: 8px;
}
.infra-form :deep(.el-form-item__content) {
  align-items: flex-start;
}
.field-stack {
  width: 100%;
}
.field-inline {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px 12px;
}
.field-tip {
  margin-top: 6px;
  color: var(--el-text-color-secondary);
  font-size: 13px;
  line-height: 1.5;
}
.field-tip-inline {
  color: var(--el-text-color-secondary);
  font-size: 13px;
  line-height: 1.5;
  white-space: nowrap;
}
.field-tip :deep(.el-button) {
  vertical-align: baseline;
  padding: 0 2px;
  height: auto;
}
</style>
