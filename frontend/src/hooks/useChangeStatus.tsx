import { App, Form, Input } from 'antd'
import { useState } from 'react'
import { errorMessage, updateParcelStatus, type Parcel, type ParcelStatus } from '../api'

/**
 * เปลี่ยนสถานะพัสดุ ถามยืนยันทุกครั้ง ถ้ายกเลิกต้องกรอกเหตุผลก่อน แล้วแจ้งผล
 * onSettled ทำงานทั้งตอนสำเร็จและไม่สำเร็จ เพราะถ้าได้ 409 แปลว่าข้อมูลบนจออาจเก่าแล้ว
 */
export function useChangeStatus(onSettled: () => void) {
  const { message, modal } = App.useApp()
  const [savingId, setSavingId] = useState<number | null>(null)
  const [reasonForm] = Form.useForm<{ reason: string }>()

  const save = async (parcel: Parcel, next: ParcelStatus, reason?: string) => {
    setSavingId(parcel.id)
    try {
      await updateParcelStatus(parcel.id, next, reason)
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
      modal.confirm({
        title: `เปลี่ยนสถานะเป็น ${next}?`,
        content: `${parcel.tracking_number} จาก ${parcel.status} เป็น ${next}`,
        okText: 'เปลี่ยนสถานะ',
        cancelText: 'ไม่ใช่ตอนนี้',
        onOk: () => save(parcel, next),
      })
      return
    }
    modal.confirm({
      title: 'ยกเลิกพัสดุนี้?',
      // preserve={false} ล้างช่องเหตุผลทุกครั้งที่ปิดกล่อง
      content: (
        <Form form={reasonForm} layout="vertical" preserve={false}>
          <p>{parcel.tracking_number} ยกเลิกแล้วเปลี่ยนกลับไม่ได้</p>
          <Form.Item
            name="reason"
            label="เหตุผลที่ยกเลิก"
            rules={[{ required: true, whitespace: true, message: 'กรุณากรอกเหตุผล' }]}
          >
            <Input.TextArea rows={3} maxLength={200} showCount />
          </Form.Item>
        </Form>
      ),
      okText: 'ยกเลิกพัสดุ',
      okButtonProps: { danger: true },
      cancelText: 'ไม่ใช่ตอนนี้',
      // validateFields ไม่ผ่านจะ reject กล่องจึงยังเปิดอยู่ให้กรอกต่อ
      onOk: async () => {
        const { reason } = await reasonForm.validateFields()
        await save(parcel, next, reason)
      },
    })
  }

  return { changeStatus, savingId }
}
