export const PARCEL_STATUSES = ['PENDING', 'PACKED', 'SHIPPED', 'DELIVERED', 'CANCELLED'] as const

export type ParcelStatus = (typeof PARCEL_STATUSES)[number]

export interface Parcel {
  id: number
  tracking_number: string
  sender_name: string
  receiver_name: string
  destination: string
  status: ParcelStatus
  cancel_reason: string | null // มีค่าเฉพาะพัสดุที่ยกเลิก
  // backend คำนวณให้ตามกฎสถานะ หน้าเว็บจึงไม่ต้องเขียนกฎซ้ำ
  allowed_next_statuses: ParcelStatus[]
  created_at: string
  updated_at: string
}

export interface ParcelList {
  items: Parcel[]
  page: number
  page_size: number
  total: number
}

export type CreateParcelInput = Pick<Parcel, 'sender_name' | 'receiver_name' | 'destination'>

const CONNECTION_ERROR = 'เชื่อมต่อเซิร์ฟเวอร์ไม่ได้'

export class ApiError extends Error {
  status: number // 0 = ติดต่อ backend ไม่ได้

  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response
  try {
    response = await fetch(`/api${path}`, {
      ...init,
      headers: { 'Content-Type': 'application/json' },
    })
  } catch {
    throw new ApiError(CONNECTION_ERROR, 0)
  }

  // proxy อาจตอบเป็น HTML หรือ body ว่างเมื่อ backend ล่ม จึงอ่าน JSON ไม่ได้
  const body = await response.json().catch(() => null)
  if (!response.ok || body === null) {
    throw new ApiError(body?.error ?? CONNECTION_ERROR, response.status)
  }
  return body
}

export function listParcels(params: { page: number; pageSize: number; status?: ParcelStatus; q?: string }) {
  const query = new URLSearchParams({
    page: String(params.page),
    page_size: String(params.pageSize),
  })
  if (params.status) query.set('status', params.status)
  if (params.q) query.set('q', params.q)
  return request<ParcelList>(`/parcels?${query}`)
}

export function getParcel(id: number) {
  return request<Parcel>(`/parcels/${id}`)
}

export function createParcel(input: CreateParcelInput) {
  return request<Parcel>('/parcels', { method: 'POST', body: JSON.stringify(input) })
}

export function updateParcelStatus(id: number, status: ParcelStatus, reason?: string) {
  return request<Parcel>(`/parcels/${id}/status`, {
    method: 'PATCH',
    body: JSON.stringify({ status, reason }),
  })
}

export function errorMessage(error: unknown) {
  return error instanceof ApiError ? error.message : 'เกิดข้อผิดพลาด กรุณาลองใหม่'
}
