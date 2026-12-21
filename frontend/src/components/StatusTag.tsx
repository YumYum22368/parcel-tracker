import { Tag } from 'antd'
import type { ParcelStatus } from '../api'

const STATUS_COLOR: Record<ParcelStatus, string> = {
  PENDING: 'gold',
  PACKED: 'blue',
  SHIPPED: 'purple',
  DELIVERED: 'green',
  CANCELLED: 'red',
}

export default function StatusTag({ status }: { status: ParcelStatus }) {
  return <Tag color={STATUS_COLOR[status]}>{status}</Tag>
}
