import { ElMessage, ElMessageBox } from 'element-plus'
import type { ElMessageBoxOptions } from 'element-plus'

// 显示消息提示
export const showMessage = {
  success: (message: string) => {
    ElMessage.success(message)
  },
  error: (message: string) => {
    ElMessage.error(message)
  },
  warning: (message: string) => {
    ElMessage.warning(message)
  },
  info: (message: string) => {
    ElMessage.info(message)
  }
}

// 显示确认对话框
export const showConfirm = (
  message: string,
  title = '提示',
  options?: Partial<ElMessageBoxOptions>
) => {
  return ElMessageBox.confirm(message, title, {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
    ...options
  })
}
