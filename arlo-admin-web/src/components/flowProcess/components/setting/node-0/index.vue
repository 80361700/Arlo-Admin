<template>
  <div>
    <el-form ref="formRef" :model="props.data.node" :rules="rules" label-width="auto" label-position="top">
      <el-form-item label="节点名称" prop="nodeName">
        <el-input v-model="props.data.node.nodeName"></el-input>
      </el-form-item>
      <el-form-item label="节点key" prop="nodeKey">
        <el-input v-model="props.data.node.nodeKey"></el-input>
      </el-form-item>
      <el-form-item label="谁可以发起审批" prop="nodeAssigneeList">
        <div class="selectBtn">
          <el-button icon="Plus" round type="primary" @click="handleRole">选择角色</el-button>
        </div>
        
        <div v-if="props.data?.node?.nodeAssigneeList?.length" class="tags">
          <el-tag v-for="(item, index) in props.data?.node?.nodeAssigneeList" :key="index" closable @close="roleDelete(index)">{{item.name}}</el-tag>
        </div>
        <div v-else style="padding-top: 10px; width: 100%;">
          <el-alert title="不指定则默认所有人都可发起此审批" type="info" show-icon :closable="false" />
        </div>

      </el-form-item>

      <el-form-item label="添加子表单" prop="actionUrl">
        <div class="selectBtn">
          <el-button icon="Plus" round type="primary" @click="handleSubForm">选择子表单</el-button>
        </div>
        <div v-if="subFormTag" class="sub-form-row">
          <el-tag closable @close="clearSubForm">{{ subFormTag.name }}</el-tag>
          <el-button link type="primary" :icon="View" :loading="previewLoading" @click="previewSubForm">
            表单预览
          </el-button>
        </div>
      </el-form-item>

      <el-form-item label="表单权限">
        <div class="table">
          <el-table :data="props.data?.node?.extendConfig?.formConfig" border style="width: 100%">
            <el-table-column prop="label" label="表单字段" />
            <el-table-column prop="opera" label="操作" width="210">
              <template #default="scope">
                <el-radio-group v-model="scope.row.opera" size="small">
                  <el-radio :value="0">只读</el-radio>
                  <el-radio :value="1">编辑</el-radio>
                  <el-radio :value="2">隐藏</el-radio>
                </el-radio-group>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-form-item>
    </el-form>

    <role-select ref="roleRef" @success="roleSuccess"></role-select>
    <form-select ref="formSelectRef" :form-types="[1]" @success="subFormSuccess"></form-select>

    <el-dialog
      v-model="previewVisible"
      title="表单预览"
      width="720px"
      destroy-on-close
      append-to-body
    >
      <div v-loading="previewLoading" class="sub-form-preview">
        <EBuilder v-if="previewSchema" :page-schema="previewSchema" disabled />
        <el-empty v-else-if="!previewLoading" description="暂无表单内容" :image-size="72" />
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">

import { ref, defineProps, defineExpose, watch, computed } from "vue"
import { View } from "@element-plus/icons-vue"
import { EBuilder, type PageSchema } from "epic-designer"
import { ElMessage } from "element-plus"
import roleSelect from "../../common/role/index.vue"
import formSelect from "../../common/form/index.vue"
import { getMergedFormConfig } from "../../common/utils"
import { getFlowForm } from "@/api"
import { normalizeProcessForm } from "@/views/flow/process/components/formSchema"

const props = defineProps<{ 
  data: any, 
  flow: any,
}>()

const rules = ref({
  nodeName: [
    { required: true, message: '请输入节点名称', trigger: 'blur' },
  ],
  nodeKey: [
    { required: true, message: '请输入节点key', trigger: 'blur' },
  ],
})

const formRef = ref()
const getFormRef = () => {
  return formRef.value
}

defineExpose({
  getFormRef,
})


props.data.node = Object.assign({
  actionUrl: '',
  extendConfig: {
    formConfig: [],
  },
  nodeAssigneeList: [],
}, props.data.node)
if (!props.data.node.extendConfig || typeof props.data.node.extendConfig !== 'object') {
  props.data.node.extendConfig = { formConfig: [] }
}
if (props.data.node.actionUrl == null) props.data.node.actionUrl = ''

function parseActionUrl(url: string) {
  const raw = String(url || '').trim()
  if (!raw) return null
  const idx = raw.indexOf(':')
  if (idx < 0) {
    const id = Number(raw)
    return Number.isFinite(id) && id > 0 ? { id, name: raw } : null
  }
  const id = Number(raw.slice(0, idx))
  const name = raw.slice(idx + 1) || String(id)
  if (!Number.isFinite(id) || id <= 0) return null
  return { id, name }
}

/** 主表单 + 子表单字段进权限表；发起人默认可编辑 */
async function syncFormConfigWithSubForm() {
  if (!props.data?.node?.extendConfig) return
  const sources: { form: any; defaultOpera: 0 | 1 | 2 }[] = [
    { form: props.flow.processForm, defaultOpera: 1 },
  ]
  const sub = parseActionUrl(props.data.node.actionUrl)
  if (sub?.id) {
    try {
      const res = await getFlowForm(sub.id)
      sources.push({ form: res.data?.formSchema, defaultOpera: 1 })
    } catch {
      /* 保留主表单权限 */
    }
  }
  let next = getMergedFormConfig(sources, props.data.node.extendConfig.formConfig)
  // 发起人全「只读」基本不可用；视为历史默认误配，纠正为可编辑
  if (next.length && next.every((c: any) => Number(c.opera) === 0)) {
    next = next.map((c: any) => ({ ...c, opera: 1 }))
  }
  props.data.node.extendConfig.formConfig = next
}

void syncFormConfigWithSubForm()

watch(
  () => [props.flow?.processForm, props.data?.node?.actionUrl],
  () => {
    void syncFormConfigWithSubForm()
  },
  { deep: true },
)

const subFormTag = computed(() => parseActionUrl(props.data?.node?.actionUrl))

const formSelectRef = ref()
function handleSubForm() {
  formSelectRef.value?.init({ formId: subFormTag.value?.id })
}

function clearSubForm() {
  props.data.node.actionUrl = ''
  void syncFormConfigWithSubForm()
}

function subFormSuccess(item: { id: number; name: string; formType?: number }) {
  if (Number(item.formType) === 2) {
    ElMessage.warning('子表单仅支持设计表单')
    return
  }
  props.data.node.actionUrl = `${item.id}:${item.name}`
  void syncFormConfigWithSubForm()
}

const previewVisible = ref(false)
const previewLoading = ref(false)
const previewSchema = ref<PageSchema | null>(null)

async function previewSubForm() {
  const sub = subFormTag.value
  if (!sub?.id) return
  previewVisible.value = true
  previewLoading.value = true
  previewSchema.value = null
  try {
    const res = await getFlowForm(sub.id)
    previewSchema.value = normalizeProcessForm(res.data?.formSchema)
  } catch {
    ElMessage.error('加载子表单失败')
    previewVisible.value = false
  } finally {
    previewLoading.value = false
  }
}

const roleRef = ref()
const handleRole = () => {
  roleRef.value.init({
    selectData: props.data.node.nodeAssigneeList
  })
}
const roleSuccess = (e: any) => {
  props.data.node.nodeAssigneeList = e
}
const roleDelete = (i: number) => {
  props.data.node.nodeAssigneeList.splice(i, 1)
}

</script>

<style lang="scss" scoped>

.tags {
  width: 100%;
  padding-top: 10px;
  :deep(.el-tag) {
    margin-right: 10px;
  }
  .tips {
    font-size: 14px;
    color: #999;
  }
}
.sub-form-row {
  width: 100%;
  padding-top: 10px;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.sub-form-preview {
  min-height: 120px;
}
.table {
  width: 100%;
  :deep(.el-radio) {
    margin-right: 15px;
  }
}
.selectBtn {
  display: flex;
  .tips {
    font-size: 14px;
    padding-left: 10px;
    color: #999;
  }
}


</style>
