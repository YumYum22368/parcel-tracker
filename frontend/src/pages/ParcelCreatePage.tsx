import { ArrowLeftOutlined } from '@ant-design/icons'
import { App, Button, Card, Flex, Form, Input } from 'antd'
import { useState } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { createParcel, errorMessage, type CreateParcelInput } from '../api'

const FIELDS: { name: keyof CreateParcelInput; label: string }[] = [
  { name: 'sender_name', label: 'ชื่อผู้ส่ง' },
  { name: 'receiver_name', label: 'ชื่อผู้รับ' },
  { name: 'destination', label: 'ที่อยู่' },
]

export default function ParcelCreatePage() {
  const { message } = App.useApp()
  const navigate = useNavigate()
  const [isSaving, setIsSaving] = useState(false)

  // หน้ารายการส่งตัวกรองและเลขหน้ามาด้วย กลับไปแล้วจะได้หน้าเดิม
  const { state } = useLocation()
  const listUrl = `/parcels${state?.from ?? ''}`

  const save = async (input: CreateParcelInput) => {
    setIsSaving(true)
    try {
      const parcel = await createParcel(input)
      message.success(`สร้างพัสดุ ${parcel.tracking_number} แล้ว`)
      // replace ทำให้กดย้อนกลับแล้วไม่กลับมาหน้าฟอร์มที่บันทึกไปแล้ว
      navigate(`/parcels/${parcel.id}`, { replace: true })
    } catch (error) {
      // ไม่ล้างฟอร์ม ผู้ใช้จะได้แก้แล้วส่งใหม่ได้เลย
      message.error(errorMessage(error))
      setIsSaving(false)
    }
  }

  // โครงเดียวกับหน้ารายละเอียด: ปุ่มกลับอยู่เหนือการ์ด ปุ่มบันทึกอยู่ท้ายการ์ด
  return (
    <Flex vertical gap="middle" align="start">
      <Button icon={<ArrowLeftOutlined />} onClick={() => navigate(listUrl)}>
        กลับไปหน้ารายการ
      </Button>
      <Card title="สร้างพัสดุใหม่" style={{ width: '100%' }}>
        <Form<CreateParcelInput> layout="vertical" onFinish={save} disabled={isSaving} style={{ maxWidth: 560 }}>
          {FIELDS.map(({ name, label }) => (
            <Form.Item
              key={name}
              name={name}
              label={label}
              rules={[
                { required: true, whitespace: true, message: `กรุณากรอก${label}` },
                { max: 200, message: 'ต้องยาวไม่เกิน 200 ตัวอักษร' },
              ]}
            >
              <Input />
            </Form.Item>
          ))}
          <Button type="primary" htmlType="submit" loading={isSaving}>
            บันทึก
          </Button>
        </Form>
      </Card>
    </Flex>
  )
}
