import dayjs from 'dayjs'
import 'dayjs/locale/zh-cn'
import relativeTime from 'dayjs/plugin/relativeTime'

dayjs.locale('zh-cn')
dayjs.extend(relativeTime)

// 格式化日期时间
export const formatDateTime = (
  date: string | Date,
  format = 'YYYY-MM-DD HH:mm:ss'
): string => {
  return dayjs(date).format(format)
}

// 格式化日期
export const formatDate = (date: string | Date): string => {
  return dayjs(date).format('YYYY-MM-DD')
}

// 格式化时间
export const formatTime = (date: string | Date): string => {
  return dayjs(date).format('HH:mm:ss')
}

// 相对时间
export const fromNow = (date: string | Date): string => {
  return dayjs(date).fromNow()
}

// 格式化相对时间（别名）
export const formatRelativeTime = (date: string | Date): string => {
  return dayjs(date).fromNow()
}

// 获取今天开始时间
export const getToday = (): string => {
  return dayjs().startOf('day').format('YYYY-MM-DD HH:mm:ss')
}

// 获取本周开始时间
export const getThisWeek = (): string => {
  return dayjs().startOf('week').format('YYYY-MM-DD HH:mm:ss')
}

// 获取本月开始时间
export const getThisMonth = (): string => {
  return dayjs().startOf('month').format('YYYY-MM-DD HH:mm:ss')
}

// 判断是否为今天
export const isToday = (date: string | Date): boolean => {
  return dayjs(date).isSame(dayjs(), 'day')
}

// 计算时间差（天数）
export const diffDays = (date1: string | Date, date2: string | Date): number => {
  return dayjs(date1).diff(dayjs(date2), 'day')
}
