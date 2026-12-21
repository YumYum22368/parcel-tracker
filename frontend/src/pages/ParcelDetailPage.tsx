import { ArrowLeftOutlined } from '@ant-design/icons'
import { Button, Card, Descriptions, Flex, Result, Spin, Typography } from 'antd'
import dayjs from 'dayjs'
import { useEffect, useState } from 'react'
import { useLocation, useNavigate, useParams } from 'react-router-dom'
import { ApiError, errorMessage, getParcel, type Parcel } from '../api'
import StatusTag from '../components/StatusTag'
import { useChangeStatus } from '../hooks/useChangeStatus'

const formatDate = (value: string) => dayjs(value).format('DD/MM/YYYY HH:mm')

export default function ParcelDetailPage() {
  const navigate = useNavigate()
  const { id } = useParams()

  // หน้ารายการส่งตัวกรองและเลขหน้ามาด้วย ถ้าเปิดจากลิงก์ตรงๆ จะไม่มีค่านี้
  const { state } = useLocation()
  const listUrl = `/parcels${state?.from ?? ''}`

  const [parcelData, setParcelData] = useState<Parcel | null>(null)
  const [parcelMgt, setParcelMgt] = useState({ is_loading: true, error_status: 0, error_message: '', reload_count: 0 })

  const reload = () => setParcelMgt((prev) => ({ ...prev, reload_count: prev.reload_count + 1 }))
  const { changeStatus, savingId } = useChangeStatus(reload)

  useEffect(() => {
    let isLatest = true
    const load = async () => {
      setParcelMgt((prev) => ({ ...prev, is_loading: true, error_status: 0, error_message: '' }))
      try {
        const parcel = await getParcel(Number(id))
        if (isLatest) setParcelData(parcel)
      } catch (error) {
        if (!isLatest) return
        setParcelData(null)
        setParcelMgt((prev) => ({
          ...prev,
          error_status: error instanceof ApiError ? error.status : 0,
          error_message: errorMessage(error),
        }))
      } finally {
        if (isLatest) setParcelMgt((prev) => ({ ...prev, is_loading: false }))
      }
    }
    void load()
    return () => {
      isLatest = false
    }
  }, [id, parcelMgt.reload_count])

  const backButton = (
    <Button icon={<ArrowLeftOutlined />} onClick={() => navigate(listUrl)}>
      กลับไปหน้ารายการ
    </Button>
  )

  if (parcelMgt.error_message) {
    // 400 คือ id ใน URL ไม่ใช่ตัวเลข สำหรับผู้ใช้ก็คือไม่มีพัสดุนี้
    const isNotFound = [400, 404].includes(parcelMgt.error_status)
    return (
      <Result
        status={isNotFound ? '404' : 'error'}
        title={isNotFound ? 'ไม่พบพัสดุนี้' : parcelMgt.error_message}
        extra={
          <Flex justify="center" gap="small">
            {backButton}
            {!isNotFound && (
              <Button type="primary" onClick={reload}>
                ลองใหม่
              </Button>
            )}
          </Flex>
        }
      />
    )
  }

  if (!parcelData) return <Spin size="large" style={{ display: 'block', margin: '80px auto' }} />

  const isBusy = parcelMgt.is_loading || savingId !== null

  return (
    <Flex vertical gap="middle" align="start">
      {backButton}
      <Card
        style={{ width: '100%' }}
        title={
          <Flex gap="small" align="center" wrap>
            <Typography.Text copyable>{parcelData.tracking_number}</Typography.Text>
            <StatusTag status={parcelData.status} />
          </Flex>
        }
      >
        <Descriptions
          column={1}
          items={[
            { key: 'id', label: 'ID', children: parcelData.id },
            { key: 'sender', label: 'ผู้ส่ง', children: parcelData.sender_name },
            { key: 'receiver', label: 'ผู้รับ', children: parcelData.receiver_name },
            { key: 'destination', label: 'ที่อยู่', children: parcelData.destination },
            { key: 'created', label: 'สร้างเมื่อ', children: formatDate(parcelData.created_at) },
            { key: 'updated', label: 'แก้ไขล่าสุด', children: formatDate(parcelData.updated_at) },
            ...(parcelData.cancel_reason
              ? [{ key: 'reason', label: 'เหตุผลที่ยกเลิก', children: parcelData.cancel_reason }]
              : []),
          ]}
        />
        <Typography.Title level={5} style={{ marginTop: 16 }}>เปลี่ยนสถานะ</Typography.Title>
        {parcelData.allowed_next_statuses.length === 0 ? (
          <Typography.Text type="secondary">สถานะนี้เป็นสถานะสุดท้าย เปลี่ยนต่อไม่ได้</Typography.Text>
        ) : (
          <Flex gap="small" wrap>
            {parcelData.allowed_next_statuses.map((next) => (
              <Button
                key={next}
                type={next === 'CANCELLED' ? 'default' : 'primary'}
                danger={next === 'CANCELLED'}
                disabled={isBusy}
                onClick={() => changeStatus(parcelData, next)}
              >
                {next === 'CANCELLED' ? 'ยกเลิกพัสดุ' : `เปลี่ยนเป็น ${next}`}
              </Button>
            ))}
            {isBusy && <Spin />}
          </Flex>
        )}
      </Card>
    </Flex>
  )
}
