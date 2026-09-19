<template>
  <div class="form-design">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>表单设计</span>
          <el-button type="primary" @click="handleSave">
            <el-icon><Check /></el-icon> 保存设计
          </el-button>
        </div>
      </template>
      <div class="design-container">
        <!-- 左侧字段库 -->
        <div class="field-library">
          <h3>字段库</h3>
          <div class="field-items">
            <div class="field-item" @click="addField('input')">
              <el-icon><Edit /></el-icon>
              <span>单行文本</span>
            </div>
            <div class="field-item" @click="addField('textarea')">
              <el-icon><Document /></el-icon>
              <span>多行文本</span>
            </div>
            <div class="field-item" @click="addField('number')">
              <el-icon><DataAnalysis /></el-icon>
              <span>数字</span>
            </div>
            <div class="field-item" @click="addField('date')">
              <el-icon><Calendar /></el-icon>
              <span>日期</span>
            </div>
            <div class="field-item" @click="addField('datetime')">
              <el-icon><Timer /></el-icon>
              <span>日期时间</span>
            </div>
            <div class="field-item" @click="addField('select')">
              <el-icon><Operation /></el-icon>
              <span>下拉选择</span>
            </div>
            <div class="field-item" @click="addField('radio')">
              <el-icon><View /></el-icon>
              <span>单选按钮</span>
            </div>
            <div class="field-item" @click="addField('checkbox')">
              <el-icon><Check /></el-icon>
              <span>复选框</span>
            </div>
            <div class="field-item" @click="addField('file')">
              <el-icon><Upload /></el-icon>
              <span>文件上传</span>
            </div>
            <div class="field-item" @click="addField('image')">
              <el-icon><Picture /></el-icon>
              <span>图片上传</span>
            </div>
          </div>
        </div>

        <!-- 中间表单设计区 -->
        <div class="form-preview">
          <h3>表单预览</h3>
          <div class="form-content">
            <el-form :model="formData" label-width="100px">
              <div v-for="field in fieldList" :key="field.id" class="form-field">
                <el-form-item :label="field.fieldLabel" :required="field.required">
                  <component :is="getFieldComponent(field.fieldType)" 
                    v-model="formData[field.fieldName]" 
                    :placeholder="field.placeholder"
                    :readonly="field.readonly"
                    :disabled="field.disabled"
                    :options="field.options ? JSON.parse(field.options) : []"
                  />
                </el-form-item>
              </div>
            </el-form>
          </div>
        </div>

        <!-- 右侧字段属性 -->
        <div class="field-properties">
          <h3>字段属性</h3>
          <div v-if="selectedField">
            <el-form :model="selectedField" label-width="80px">
              <el-form-item label="字段名称">
                <el-input v-model="selectedField.fieldName" placeholder="请输入字段名称" />
              </el-form-item>
              <el-form-item label="显示文本">
                <el-input v-model="selectedField.fieldLabel" placeholder="请输入显示文本" />
              </el-form-item>
              <el-form-item label="字段类型">
                <el-select v-model="selectedField.fieldType" placeholder="请选择字段类型" disabled>
                  <el-option label="单行文本" value="input" />
                  <el-option label="多行文本" value="textarea" />
                  <el-option label="数字" value="number" />
                  <el-option label="日期" value="date" />
                  <el-option label="日期时间" value="datetime" />
                  <el-option label="下拉选择" value="select" />
                  <el-option label="单选按钮" value="radio" />
                  <el-option label="复选框" value="checkbox" />
                  <el-option label="文件上传" value="file" />
                  <el-option label="图片上传" value="image" />
                </el-select>
              </el-form-item>
              <el-form-item label="默认值">
                <el-input v-model="selectedField.fieldValue" placeholder="请输入默认值" />
              </el-form-item>
              <el-form-item label="占位符">
                <el-input v-model="selectedField.placeholder" placeholder="请输入占位符" />
              </el-form-item>
              <el-form-item label="是否必填">
                <el-switch v-model="selectedField.required" />
              </el-form-item>
              <el-form-item label="是否只读">
                <el-switch v-model="selectedField.readonly" />
              </el-form-item>
              <el-form-item label="是否禁用">
                <el-switch v-model="selectedField.disabled" />
              </el-form-item>
              <el-form-item label="排序">
                <el-input-number v-model="selectedField.sort" :min="0" />
              </el-form-item>
              <el-form-item label="选项" v-if="['select', 'radio', 'checkbox'].includes(selectedField.fieldType)">
                <el-input v-model="fieldOptions" type="textarea" :rows="4" placeholder="请输入选项，格式：值1|文本1;值2|文本2" />
              </el-form-item>
              <el-form-item>
                <el-button type="danger" @click="deleteField(selectedField.id)">
                  <el-icon><Delete /></el-icon> 删除字段
                </el-button>
              </el-form-item>
            </el-form>
          </div>
          <div v-else class="no-field-selected">
            请选择一个字段进行编辑
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Check, Edit, Document, DataAnalysis, Calendar, Timer, Operation, View, Upload, Picture, Delete } from '@element-plus/icons-vue'
import { getForm, listFormFields, addFormField, updateFormField, delFormField } from '@/api/onlineReport'
import { useRoute } from 'vue-router'

const route = useRoute()
const formId = route.params.id

const fieldList = ref([])
const selectedField = ref(null)
const formData = ref({})
const fieldOptions = ref('')

const getFieldComponent = (type) => {
  switch (type) {
    case 'input':
      return 'el-input'
    case 'textarea':
      return 'el-input'
    case 'number':
      return 'el-input-number'
    case 'date':
      return 'el-date-picker'
    case 'datetime':
      return 'el-date-picker'
    case 'select':
      return 'el-select'
    case 'radio':
      return 'el-radio-group'
    case 'checkbox':
      return 'el-checkbox-group'
    case 'file':
      return 'el-upload'
    case 'image':
      return 'el-upload'
    default:
      return 'el-input'
  }
}

const addField = (type) => {
  const newField = {
    id: Date.now().toString(),
    formId: formId,
    fieldName: `field_${Date.now()}`,
    fieldLabel: `字段${fieldList.value.length + 1}`,
    fieldType: type,
    fieldValue: '',
    placeholder: '',
    required: false,
    readonly: false,
    disabled: false,
    sort: fieldList.value.length,
    options: '[]'
  }
  fieldList.value.push(newField)
  selectedField.value = newField
  formData.value[newField.fieldName] = ''
}

const deleteField = (id) => {
  const index = fieldList.value.findIndex(field => field.id === id)
  if (index > -1) {
    delete formData.value[fieldList.value[index].fieldName]
    fieldList.value.splice(index, 1)
    selectedField.value = null
  }
}

const handleSave = async () => {
  try {
    // 保存字段
    for (const field of fieldList.value) {
      if (field.id) {
        await updateFormField(field.id, field)
      } else {
        await addFormField(field)
      }
    }
    ElMessage.success('保存成功')
  } catch (error) {
    console.error('保存失败:', error)
    ElMessage.error('保存失败')
  }
}

const getFormFields = async () => {
  try {
    const res = await listFormFields(formId)
    if (res) {
      fieldList.value = res
      // 初始化表单数据
      for (const field of fieldList.value) {
        formData.value[field.fieldName] = field.fieldValue
      }
    }
  } catch (error) {
    console.error('获取表单字段失败:', error)
    ElMessage.error('获取表单字段失败')
  }
}

watch(selectedField, (newField) => {
  if (newField && newField.options) {
    try {
      const options = JSON.parse(newField.options)
      fieldOptions.value = options.map(opt => `${opt.value}|${opt.label}`).join(';')
    } catch (e) {
      fieldOptions.value = ''
    }
  }
}, { deep: true })

watch(fieldOptions, (newOptions) => {
  if (selectedField.value) {
    const options = newOptions.split(';').filter(opt => opt).map(opt => {
      const [value, label] = opt.split('|')
      return { value, label: label || value }
    })
    selectedField.value.options = JSON.stringify(options)
  }
})

onMounted(() => {
  getFormFields()
})
</script>

<style lang="scss" scoped>
.form-design {
  padding: 20px;
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .design-container {
    display: flex;
    gap: 20px;
    margin-top: 20px;
    .field-library {
      width: 200px;
      border: 1px solid #e4e7ed;
      border-radius: 4px;
      padding: 15px;
      h3 {
        margin-bottom: 15px;
        font-size: 16px;
        font-weight: bold;
      }
      .field-items {
        display: grid;
        grid-template-columns: 1fr;
        gap: 10px;
        .field-item {
          display: flex;
          align-items: center;
          gap: 10px;
          padding: 10px;
          border: 1px solid #e4e7ed;
          border-radius: 4px;
          cursor: pointer;
          &:hover {
            border-color: #409eff;
            background-color: #ecf5ff;
          }
        }
      }
    }
    .form-preview {
      flex: 1;
      border: 1px solid #e4e7ed;
      border-radius: 4px;
      padding: 15px;
      h3 {
        margin-bottom: 15px;
        font-size: 16px;
        font-weight: bold;
      }
      .form-content {
        background-color: #f5f7fa;
        padding: 20px;
        border-radius: 4px;
      }
    }
    .field-properties {
      width: 300px;
      border: 1px solid #e4e7ed;
      border-radius: 4px;
      padding: 15px;
      h3 {
        margin-bottom: 15px;
        font-size: 16px;
        font-weight: bold;
      }
      .no-field-selected {
        text-align: center;
        color: #909399;
        padding: 50px 0;
      }
    }
  }
}
</style>
