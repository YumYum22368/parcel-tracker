import { App } from 'antd'
import { useState } from 'react'
import { errorMessage, updateParcelStatus, type Parcel, type ParcelStatus } from '../api'

/**
 * เปลี่ยนสถานะพัสดุ พร้อมถามยืนยันก่อนยกเลิกและแจ้งผล
 * onSettled ทำงานทั้งตอนสำเร็จและไม่สำเร็จ เพราะถ้าได้ 409 แปลว่าข้อมูลบนจออาจเก่าแล้ว
 */
export function useChangeStatus(onSettled: () => void) {
  const { message, modal } = App.useApp()
  const [savingId, setSavingId] = useState<number | null>(null)

  const save = async (parcel: Parcel, next: ParcelStatus) => {
    setSavingId(parcel.id)
    try {
      await updateParcelStatus(parcel.id, next)
      message.success(`เปลี่ยน ${parcel.tracking_number} เป็น ${next} แล้ว`)
    } catch (error) {
      message.error(errorMessage(error))
    } finally {
      setSavingId(null)
      onSettled()
    }
  }

  const changeStatus = (parcel: Parcel, next: ParcelStatus) => {
    if (next !== 'CANCELLED') {
      void save(parcel, next)
      return
    }
    modal.confirm({
      title: 'ยกเลิกพัสดุนี้?',
      content: `${parcel.tracking_number} ยกเลิกแล้วเปลี่ยนกลับไม่ได้`,
      okText: 'ยกเลิกพัสดุ',
      okButtonProps: { danger: true },
      cancelText: 'ไม่ใช่ตอนนี้',
      onOk: () => save(parcel, next),
    })
  }

  return { changeStatus, savingId }
}
